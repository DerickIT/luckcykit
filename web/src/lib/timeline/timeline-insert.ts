// 时间线新增素材的入轨决策（纯函数，供画布时间线弹窗与测试共用）。
//
// 规则：
// - 音频在播放头处找不到空位时自动新建音频轨，而不是把背景音乐推到旁白后面。
//   后端编译把各音频片段的 StartMs 一起 amix，因此多音频轨可以同时发声。
// - 视频画面在导出时按时间串行拼接（全局不允许重叠），所以视频仍落回目标轨的
//   最近空位或轨尾，不新建视频轨。

import type { TimelineClip, TimelineProject, TimelineTrack } from "@/types/timeline";
import { findNearestAvailablePlacement } from "./timeline-placement";

export type MediaInsertionKind = "video" | "audio";

export type MediaInsertionPlan = {
    trackId: string;
    startMs: number;
    /** 本次插入需要同时写入时间线的新音频轨 */
    createdTrack?: TimelineTrack;
};

export type PlanMediaInsertionArgs = {
    kind: MediaInsertionKind;
    targetStartMs: number;
    durationMs: number;
    clips: TimelineClip[];
    tracks: TimelineTrack[];
};

const MAX_AUDIO_TRACKS = 6;

/** 下一条可新增的音频轨（保持 id/label/order 与既有轨道一致）。 */
export function nextAudioTrack(project: Pick<TimelineProject, "tracks">): TimelineTrack | null {
    const audioTracks = project.tracks.filter((track) => track.kind === "audio");
    if (audioTracks.length >= MAX_AUDIO_TRACKS) return null;
    const ids = new Set(project.tracks.map((track) => track.id));
    let index = audioTracks.length + 1;
    while (ids.has(`audio-${index}`)) index += 1;
    const labels = new Set(project.tracks.map((track) => track.label));
    let labelIndex = audioTracks.length + 1;
    while (labels.has(`音频 ${labelIndex}`)) labelIndex += 1;
    const order = project.tracks.reduce((max, track) => Math.max(max, track.order), -1) + 1;
    return { id: `audio-${index}`, kind: "audio", label: `音频 ${labelIndex}`, order };
}

function orderedTracks(tracks: TimelineTrack[], kind: MediaInsertionKind): TimelineTrack[] {
    return tracks
        .filter((track) => track.kind === kind && !track.locked)
        .slice()
        .sort((a, b) => a.order - b.order || a.id.localeCompare(b.id));
}

/**
 * 返回素材入轨位置。音频优先占用播放头处正好可放的音频轨；没有空位时新建音频轨。
 * 视频沿用最近空位/轨尾追加，避免破坏导出的串行画面假设。
 */
export function planMediaInsertion({ kind, targetStartMs, durationMs, clips, tracks }: PlanMediaInsertionArgs): MediaInsertionPlan | null {
    const startMs = Math.max(0, Math.round(targetStartMs));
    const candidates = orderedTracks(tracks, kind);

    if (kind === "audio") {
        // Locked tracks cannot receive clips, but they do not prevent creating
        // another audio track while the six-track limit has not been reached.
        if (!candidates.length) {
            if (!tracks.some((track) => track.kind === "audio")) return null;
            const createdTrack = nextAudioTrack({ tracks });
            return createdTrack ? { trackId: createdTrack.id, startMs, createdTrack } : null;
        }
        for (const track of candidates) {
            const placement = findNearestAvailablePlacement({ targetStartMs: startMs, durationMs, trackId: track.id, clips });
            if (placement.fits && placement.startMs === startMs) return { trackId: track.id, startMs };
        }
        const createdTrack = nextAudioTrack({ tracks });
        if (!createdTrack) return null;
        return { trackId: createdTrack.id, startMs, createdTrack };
    }

    for (const track of candidates) {
        const placement = findNearestAvailablePlacement({ targetStartMs: startMs, durationMs, trackId: track.id, clips });
        if (placement.fits) return { trackId: track.id, startMs: placement.startMs };
    }
    const fallback = candidates[0];
    const endMs = clips
        .filter((clip) => clip.trackId === fallback.id)
        .reduce((max, clip) => Math.max(max, clip.startMs + clip.durationMs), 0);
    return { trackId: fallback.id, startMs: endMs };
}
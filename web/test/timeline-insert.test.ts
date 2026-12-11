import { describe, expect, test } from "bun:test";
import { nextAudioTrack, planMediaInsertion } from "../src/lib/timeline/timeline-insert";
import type { TimelineClip, TimelineTrack } from "../src/types/timeline";

const tracks: TimelineTrack[] = [
    { id: "video-1", kind: "video", label: "视频 1", order: 0 },
    { id: "audio-1", kind: "audio", label: "音频 1", order: 1 },
    { id: "subtitle-1", kind: "subtitle", label: "字幕 1", order: 2 },
];

const narration: TimelineClip = { id: "narration", kind: "audio", nodeId: "voice", trackId: "audio-1", startMs: 0, durationMs: 9_000, volume: 1 };

describe("planMediaInsertion", () => {
    test("音频在播放头处有空位时复用现有音轨", () => {
        const plan = planMediaInsertion({ kind: "audio", targetStartMs: 0, durationMs: 3_000, clips: [], tracks });
        expect(plan).toEqual({ trackId: "audio-1", startMs: 0 });
    });

    test("旁白占满音轨时背景音乐自动落到新音轨且保持播放头起点", () => {
        const plan = planMediaInsertion({ kind: "audio", targetStartMs: 0, durationMs: 30_000, clips: [narration], tracks });
        expect(plan?.createdTrack).toEqual({ id: "audio-2", kind: "audio", label: "音频 2", order: 3 });
        expect(plan?.trackId).toBe("audio-2");
        expect(plan?.startMs).toBe(0);
    });

    test("第二条背景音乐再新建一条音轨，且 id 与标签不重复", () => {
        const existing = tracks.concat([{ id: "audio-2", kind: "audio", label: "音频 2", order: 3 }]);
        const plan = planMediaInsertion({
            kind: "audio",
            targetStartMs: 0,
            durationMs: 30_000,
            clips: [narration, { id: "bgm", kind: "audio", nodeId: "bgm", trackId: "audio-2", startMs: 0, durationMs: 30_000, volume: 1 }],
            tracks: existing,
        });
        expect(plan?.createdTrack?.id).toBe("audio-3");
        expect(plan?.createdTrack?.label).toBe("音频 3");
        expect(plan?.createdTrack?.order).toBe(4);
    });

    test("锁定的音轨不参与入轨，但仍可新建音轨", () => {
        const locked: TimelineTrack[] = tracks.map((track) => (track.kind === "audio" ? { ...track, locked: true } : track));
        expect(planMediaInsertion({ kind: "audio", targetStartMs: 0, durationMs: 1_000, clips: [], tracks: locked })).toMatchObject({
            trackId: "audio-2",
            startMs: 0,
            createdTrack: { id: "audio-2", label: "音频 2" },
        });
    });

    test("没有音频轨时返回空，交由界面提示", () => {
        expect(planMediaInsertion({ kind: "audio", targetStartMs: 0, durationMs: 1_000, clips: [], tracks: [tracks[0]] })).toBeNull();
    });

    test("视频仍落回目标轨最近空位，不新建视频轨", () => {
        const video: TimelineClip = { id: "v1", kind: "video", nodeId: "v1", trackId: "video-1", startMs: 0, durationMs: 5_000 };
        const plan = planMediaInsertion({ kind: "video", targetStartMs: 1_000, durationMs: 2_000, clips: [video], tracks });
        expect(plan).toEqual({ trackId: "video-1", startMs: 5_000 });
    });

    test("音频轨数量达到上限时不再新建", () => {
        const full: TimelineTrack[] = [tracks[0], tracks[2]];
        for (let index = 1; index <= 6; index += 1) full.push({ id: `audio-${index}`, kind: "audio", label: `音频 ${index}`, order: index });
        const clips: TimelineClip[] = full
            .filter((track) => track.kind === "audio")
            .map((track) => ({ id: `clip-${track.id}`, kind: "audio" as const, nodeId: track.id, trackId: track.id, startMs: 0, durationMs: 60_000 }));
        expect(nextAudioTrack({ tracks: full })).toBeNull();
        expect(planMediaInsertion({ kind: "audio", targetStartMs: 0, durationMs: 5_000, clips, tracks: full })).toBeNull();
        // 有空位时仍可入轨，不受上限影响
        const free = planMediaInsertion({ kind: "audio", targetStartMs: 61_000, durationMs: 5_000, clips, tracks: full });
        expect(free?.createdTrack).toBeUndefined();
        expect(free?.startMs).toBe(61_000);
    });
});
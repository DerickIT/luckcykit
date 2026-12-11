import { expect, test } from "bun:test";
import { normalizeTimelineProject } from "../src/lib/timeline/timeline-tracks";
import { buildTimelineFromNodes, ensureTimelinePrimaryAudio, syncNodeSubtitlesToTimeline, syncTimelineSubtitleClips } from "../src/lib/timeline/timeline-build";
import { estimateNarrationSubtitleEntries } from "../src/lib/timeline/narration-subtitles";
import type { CanvasNodeData } from "../src/types/canvas";
import type { TimelineProject } from "../src/types/timeline";

test("custom tracks survive edit/save/reopen without empty duplicates", () => {
    const original: TimelineProject = {
        version: 2, durationMs: 1000, output: { width: 720, height: 1280, fps: 24 },
        tracks: [
            { id: "shots", kind: "video", label: "画面", order: 4, locked: true, muted: true },
            { id: "voice", kind: "audio", label: "旁白", order: 5 },
            { id: "captions", kind: "subtitle", label: "字幕", order: 9 },
        ],
        clips: [{ id: "v", kind: "video", nodeId: "node", trackId: "shots", startMs: 0, durationMs: 1000 }],
    };
    const edited = syncNodeSubtitlesToTimeline(normalizeTimelineProject(original), "node", [{ index: 0, startMs: 0, endMs: 1000, text: "新的一句字幕" }]);
    const reopened = normalizeTimelineProject(JSON.parse(JSON.stringify(edited)));
    expect(reopened.tracks).toEqual(original.tracks);
    expect(reopened.output).toEqual(original.output);
    expect(reopened.clips.find((clip) => clip.kind === "subtitle")?.trackId).toBe("captions");
});
test("selected narration starts at zero and defines the audio timeline end", () => {
    const nodes = [
        { id: "video", type: "video", title: "画面", metadata: { durationMs: 5_000, storageKey: "video-store" } },
        { id: "voice", type: "audio", title: "旁白", metadata: { durationMs: 9_000, storageKey: "audio-store" } },
    ] as CanvasNodeData[];
    const timeline = buildTimelineFromNodes(nodes, "voice");
    const voice = timeline.clips.find((clip) => clip.nodeId === "voice");

    expect(voice?.startMs).toBe(0);
    expect(timeline.durationMs).toBe(9_000);
});

test("starting from audio adds it to an existing timeline without moving saved clips", () => {
    const nodes = [{ id: "voice", type: "audio", title: "旁白", metadata: { durationMs: 9_000, storageKey: "audio-store" } }] as CanvasNodeData[];
    const existing: TimelineProject = {
        version: 2,
        durationMs: 5_000,
        tracks: [{ id: "video-1", kind: "video", label: "视频 1", order: 0 }, { id: "audio-1", kind: "audio", label: "音频 1", order: 1 }, { id: "subtitle-1", kind: "subtitle", label: "字幕 1", order: 2 }],
        clips: [{ id: "video-clip", kind: "video", nodeId: "video", trackId: "video-1", startMs: 0, durationMs: 5_000 }],
    };
    const next = ensureTimelinePrimaryAudio(existing, nodes, "voice");

    expect(next.clips.find((clip) => clip.nodeId === "voice")?.startMs).toBe(0);
    expect(next.clips.find((clip) => clip.id === "video-clip")).toEqual(existing.clips[0]);
    expect(next.durationMs).toBe(9_000);
});

test("legacy missing track labels/order are filled while existing default flags remain", () => {
    const legacy = normalizeTimelineProject({ tracks: [{ id: "video-1", kind: "video", locked: true, visible: false, muted: true }] as TimelineProject["tracks"] });
    expect(legacy.tracks).toHaveLength(3);
    expect(legacy.tracks[0]).toEqual({ id: "video-1", kind: "video", label: "视频 1", order: 0, locked: true, visible: false, muted: true });
});


const narrationNodes = () =>
    [
        {
            id: "voice",
            type: "audio",
            title: "旁白",
            metadata: {
                durationMs: 6_000,
                storageKey: "audio-store",
                subtitleEntries: [
                    { index: 1, startMs: 0, endMs: 2_000, text: "第一句" },
                    { index: 2, startMs: 2_000, endMs: 5_000, text: "第二句" },
                ],
            },
        },
    ] as CanvasNodeData[];

test("narration audio carries its node subtitles onto the subtitle track", () => {
    const timeline = buildTimelineFromNodes(narrationNodes(), "voice");
    const subtitles = timeline.clips.filter((clip) => clip.kind === "subtitle").sort((a, b) => a.startMs - b.startMs);

    expect(subtitles.map((clip) => [clip.startMs, clip.durationMs, clip.text])).toEqual([
        [0, 2_000, "第一句"],
        [2_000, 3_000, "第二句"],
    ]);
    expect(subtitles.every((clip) => clip.trackId === "subtitle-1")).toBe(true);
});

test("narration subtitles follow the audio clip after it is moved", () => {
    const nodes = narrationNodes();
    const built = buildTimelineFromNodes(nodes, "voice");
    const moved = { ...built, clips: built.clips.map((clip) => (clip.kind === "audio" ? { ...clip, startMs: 4_000 } : clip)) };
    const synced = syncTimelineSubtitleClips(moved, nodes);
    const subtitles = synced.clips.filter((clip) => clip.kind === "subtitle").sort((a, b) => a.startMs - b.startMs);

    expect(subtitles.map((clip) => clip.startMs)).toEqual([4_000, 6_000]);
});

test("estimated narration subtitle entries map onto the audio duration", () => {
    const entries = estimateNarrationSubtitleEntries("第一句旁白。第二句旁白。", 5_000);
    const nodes = [
        { id: "voice", type: "audio", title: "旁白", metadata: { durationMs: 5_000, storageKey: "audio-store", subtitleEntries: entries } },
    ] as CanvasNodeData[];
    const timeline = buildTimelineFromNodes(nodes, "voice");
    const subtitles = timeline.clips.filter((clip) => clip.kind === "subtitle").sort((a, b) => a.startMs - b.startMs);

    expect(subtitles).toHaveLength(2);
    expect(subtitles[0].startMs).toBe(0);
    expect(subtitles.at(-1)!.startMs + subtitles.at(-1)!.durationMs).toBe(5_000);
});

test("starting from narration adds its subtitles to an existing timeline", () => {
    const existing: TimelineProject = {
        version: 2,
        durationMs: 5_000,
        tracks: [
            { id: "video-1", kind: "video", label: "视频 1", order: 0 },
            { id: "audio-1", kind: "audio", label: "音频 1", order: 1 },
            { id: "subtitle-1", kind: "subtitle", label: "字幕 1", order: 2 },
        ],
        clips: [{ id: "video-clip", kind: "video", nodeId: "video", trackId: "video-1", startMs: 0, durationMs: 5_000 }],
    };
    const next = ensureTimelinePrimaryAudio(existing, narrationNodes(), "voice");
    const subtitles = next.clips.filter((clip) => clip.kind === "subtitle").sort((a, b) => a.startMs - b.startMs);

    expect(subtitles).toHaveLength(2);
    expect(subtitles[0].nodeId).toBe("voice");
    expect(next.clips.find((clip) => clip.id === "video-clip")).toEqual(existing.clips[0]);
});

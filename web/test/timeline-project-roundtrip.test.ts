import { expect, test } from "bun:test";
import { normalizeTimelineProject } from "../src/lib/timeline/timeline-tracks";
import { buildTimelineFromNodes, ensureTimelinePrimaryAudio, syncNodeSubtitlesToTimeline } from "../src/lib/timeline/timeline-build";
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

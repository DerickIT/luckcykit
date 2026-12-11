import { describe, expect, test } from "bun:test";
import { estimateNarrationSubtitleEntries, splitNarrationSentences } from "../src/lib/timeline/narration-subtitles";

describe("splitNarrationSentences", () => {
    test("按中文句末标点切句并保留标点", () => {
        expect(splitNarrationSentences("水，比命贵。她抬起头！真的吗？是的；走吧。")).toEqual([
            "水，比命贵。",
            "她抬起头！",
            "真的吗？",
            "是的；",
            "走吧。",
        ]);
    });

    test("换行视为独立句，英文句末标点同样切分", () => {
        expect(splitNarrationSentences("First line.\nSecond line? Third!")).toEqual(["First line.", "Second line?", "Third!"]);
    });

    test("长句优先在逗号处切分，避免一条字幕过长", () => {
        const sentences = splitNarrationSentences("末日的第三十七天，水比命贵，所有人都在等一场雨，只有他还记得海的味道。", 14);
        expect(sentences.length).toBeGreaterThan(1);
        for (const sentence of sentences) {
            expect(sentence.replace(/\s+/g, "").length).toBeLessThanOrEqual(14);
        }
        expect(sentences.join("")).toBe("末日的第三十七天，水比命贵，所有人都在等一场雨，只有他还记得海的味道。");
    });

    test("没有任何标点的长句按字数硬切", () => {
        const text = "一".repeat(25);
        const sentences = splitNarrationSentences(text, 10);
        expect(sentences).toEqual(["一".repeat(10), "一".repeat(10), "一".repeat(5)]);
    });

    test("空白或纯标点文稿不产生字幕", () => {
        expect(splitNarrationSentences("   \n  ")).toEqual([]);
        expect(splitNarrationSentences("。！？")).toEqual([]);
    });
});

describe("estimateNarrationSubtitleEntries", () => {
    const text = "末日的第三十七天，水，比命贵。她抬起头，看见远处的火光。那一刻，所有人都安静了。";

    test("条目首尾相接并覆盖整段音频时长", () => {
        const entries = estimateNarrationSubtitleEntries(text, 9_000);
        expect(entries.length).toBe(3);
        expect(entries[0].startMs).toBe(0);
        expect(entries.at(-1)?.endMs).toBe(9_000);
        for (let index = 1; index < entries.length; index += 1) {
            expect(entries[index].startMs).toBe(entries[index - 1].endMs);
            expect(entries[index].index).toBe(index + 1);
            expect(entries[index].endMs).toBeGreaterThan(entries[index].startMs);
        }
    });

    test("字数多的句子分到更长时间", () => {
        const short = estimateNarrationSubtitleEntries("短句。这是一句明显更长的旁白台词。", 6_000);
        expect(short).toHaveLength(2);
        expect(short[1].endMs - short[1].startMs).toBeGreaterThan(short[0].endMs - short[0].startMs);
    });

    test("时长充足时每条不短于最小条目时长", () => {
        const entries = estimateNarrationSubtitleEntries("一。二。三。", 5_000);
        for (const entry of entries) {
            expect(entry.endMs - entry.startMs).toBeGreaterThanOrEqual(600);
        }
    });

    test("音频很短时按比例压缩而不是生成负时长", () => {
        const entries = estimateNarrationSubtitleEntries("第一句话。第二句话。第三句话。第四句话。", 900);
        expect(entries).toHaveLength(4);
        for (const entry of entries) {
            expect(entry.endMs).toBeGreaterThan(entry.startMs);
            expect(entry.startMs).toBeGreaterThanOrEqual(0);
        }
        expect(entries.at(-1)?.endMs).toBe(900);
    });

    test("空文稿或零时长返回空数组", () => {
        expect(estimateNarrationSubtitleEntries("", 5_000)).toEqual([]);
        expect(estimateNarrationSubtitleEntries(text, 0)).toEqual([]);
    });
});
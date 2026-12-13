import { describe, expect, it } from "vitest";
import { parse, problem, settingsProblem } from "../../apps/live/src/studio";

describe("Quick Composer", () => {
  it("keeps math, option order and key across Windows line endings", () => {
    const q = parse(
      "Чему равно $2^2$?\r\n- 2\r\n+ 4\r\n\r\nСтолица?\r\n+ Бишкек\r\n• Ош",
    );
    expect(q.map((item) => item.correct)).toEqual([1, 0]);
    expect(q[0]?.question).toBe("Чему равно $2^2$?");
    expect(q[1]?.options).toEqual(["Бишкек", "Ош"]);
  });
  it("rejects a malformed batch with the block number", () => {
    for (const lines of [
      "- a\n- b",
      "+ a\n+ b",
      "+ a\nwithout marker",
      "+ only",
    ]) {
      expect(() => parse("A\n- a\n+ b\n\nB\n" + lines)).toThrow(/Блок 2/);
    }
  });
  it("checks per-question overrides and game settings", () => {
    const q = parse("Q\n+ 0\n− 1")[0]!;
    expect(problem({ ...q, points_correct: 0 })).toBe("");
    expect(problem({ ...q, answer_time: 0 })).toBeTruthy();
    expect(settingsProblem({ max_players: 1.5 })).toBeTruthy();
    expect(settingsProblem({ question_time: 0, results_time: 0 })).toBe("");
  });
});

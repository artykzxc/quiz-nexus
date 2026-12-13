export type Settings = {
  question_time: number;
  answer_time: number;
  results_time: number;
  points_correct: number;
  progress_mode: "automatic" | "manual" | "hybrid";
  speed_bonus: boolean;
  shuffle_options: boolean;
  unlimited_time: boolean;
  max_players?: number | null;
};
export type Question = {
  question: string;
  options: string[];
  correct: number | null;
  shuffle?: boolean;
} & Partial<
  Omit<Settings, "max_players" | "progress_mode" | "shuffle_options">
>;
export type Quiz = { title: string; settings: Settings; questions: Question[] };
export type Draft = { quiz: Quiz; composer?: string };
export type DocumentData = { id: string; version: number; body: Draft };
export type Edit = (
  action: string,
  id?: string,
  version?: number,
  body?: Draft,
) => Promise<DocumentData>;
export const blank = (): Question => ({
  question: "",
  options: ["", ""],
  correct: null,
});
export function fresh(): DocumentData {
  return {
    id: "",
    version: 0,
    body: {
      quiz: {
        title: "",
        settings: {
          question_time: 3,
          answer_time: 20,
          results_time: 5,
          points_correct: 1000,
          progress_mode: "hybrid",
          speed_bonus: true,
          shuffle_options: true,
          unlimited_time: false,
        },
        questions: [blank()],
      },
    },
  };
}
export function problem(q: Question) {
  if (!q.question.trim() || Array.from(q.question.trim()).length > 500)
    return "Введите вопрос длиной до 500 символов";
  if (
    q.options.length < 2 ||
    q.options.length > 12 ||
    q.options.some((o) => !o.trim() || Array.from(o.trim()).length > 500)
  )
    return "Заполните от 2 до 12 вариантов длиной до 500 символов";
  if (q.correct == null || q.correct < 0 || q.correct >= q.options.length)
    return "Отметьте правильный ответ";
  return settingsProblem(q);
}
export function settingsProblem(s: Partial<Settings>) {
  const valid = (v: number | undefined, min: number, max: number) =>
    v == null || (v >= min && v <= max);
  if (
    !valid(s.question_time, 0, 3600) ||
    !valid(s.results_time, 0, 3600) ||
    !valid(s.answer_time, 1, 86400)
  )
    return "Проверьте длительность этапов";
  if (
    !valid(s.points_correct, 0, 100000) ||
    (s.points_correct != null && !Number.isInteger(s.points_correct))
  )
    return "Баллы должны быть целым числом от 0 до 100 000";
  if (
    !valid(s.max_players ?? undefined, 1, 1000) ||
    (s.max_players != null && !Number.isInteger(s.max_players))
  )
    return "Лимит участников должен быть целым числом от 1 до 1000";
  return "";
}
export function parse(text: string): Question[] {
  if (!text.trim()) return [];
  return text
    .trim()
    .split(/\r?\n\s*\r?\n/)
    .map((chunk, i) => {
      const [question, ...lines] = chunk.split(/\r?\n/).map((s) => s.trim());
      const fail = (reason: string) =>
        new Error("Блок " + (i + 1) + " · " + reason);
      if (lines.some((l) => !/^[-+−–—•]\s+/.test(l)))
        throw fail("Перед каждым вариантом поставьте + или − и пробел");
      if (lines.filter((l) => l.startsWith("+")).length !== 1)
        throw fail("Отметьте один правильный ответ знаком +");
      const q = {
        question: question ?? "",
        options: lines.map((l) => l.slice(1).trim()),
        correct: lines.findIndex((l) => l.startsWith("+")),
      };
      const error = problem(q);
      if (error) throw fail(error);
      return q;
    });
}

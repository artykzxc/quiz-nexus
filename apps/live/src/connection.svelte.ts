import type { Edit } from "./studio";
import { onMount } from "svelte";

export type Entry = {
  version?: number;
  id: string;
  title: string;
  time: number;
  players: number;
  total: number;
};
type Standing = { name: string; score: number; right: number };
export type View = {
  atmosphere: {
    theme: "cosmic" | "cyber" | "academic" | "festival";
    motion: boolean;
  };
  internet?: {
    state: "starting" | "online" | "error";
    qr?: string;
    link?: string;
    message?: string;
  };
  rehearsal?: boolean;
  catalog?: { quizzes: Entry[]; games: Entry[]; drafts: Entry[] };
  reportID?: string;
  report?: {
    previous?: { time: number; players: number; right: number[] };
    roster: Standing[];
    questions: {
      text: string;
      options: string[];
      correct: number;
      counts: number[];
      skipped: number;
    }[];
  };
  warning?: string;
  saved?: boolean;
  canRetry?: boolean;
  networkChanged?: boolean;
  networks?: { address: string; kind: string; label: string }[];

  room: string;
  revision: number;
  title: string;
  index: number;
  total: number;
  players: number;
  connected: number;
  answered: number;
  phase: "empty" | "lobby" | "question" | "answering" | "results" | "finished";
  name?: string;
  text?: string;
  options?: string[];
  ownAnswer?: number;
  correct?: number;
  score?: number;
  ownResult?: { correct: boolean; points: number };
  counts?: number[];
  clock: { elapsedMs: number; paused: boolean; remainingMs: number | null };
  roster?: Standing[];
  link?: string;
  qr?: string;
};
type Bridge = {
  Editing: (active: boolean) => Promise<void>;
  Studio: (s: string) => Promise<string>;
  Control: (s: string) => Promise<void>;
  Watch: (n: number) => Promise<string>;
  Stage: () => Promise<void>;
  Preview: () => Promise<void>;
};
const desktop =
  location.protocol === "wails:" || location.hostname === "wails.localhost";
const bridge = () =>
  (window as Window & { go?: { main: { Host: Bridge } } }).go?.main.Host;
export const host = desktop || location.pathname === "/host";
export const stage = location.pathname === "/stage";
export const player = !host && !stage;
const room = new URLSearchParams(location.search).get("room") ?? "";
const storage = "nexus:" + room;
function restore() {
  try {
    return sessionStorage.getItem(storage) ?? "";
  } catch {
    return "";
  }
}

export function connect() {
  const ui = $state<{
    view?: View;
    error: string;
    online: boolean;
    pending: boolean;
    now: number;
    received: number;
  }>({ error: "", online: false, pending: false, now: 0, received: 0 });
  let token = player ? restore() : "";
  let socket: WebSocket | undefined;
  let stopped = false,
    retry = 500,
    timeout = 0;
  function update(view: View) {
    if (ui.view?.phase !== view.phase || ui.view?.index !== view.index)
      ui.error = "";
    ui.view = view;
    ui.received = ui.now = performance.now();
    ui.online = true;
  }
  async function watch() {
    let revision = -1;
    while (!stopped) {
      try {
        const native = bridge();
        if (!native) {
          await new Promise((r) => setTimeout(r, 100));
          continue;
        }
        const v: View = JSON.parse(await native.Watch(revision));
        revision = v.revision;
        update(v);
      } catch (e) {
        ui.error = String(e);
        ui.online = false;
        await new Promise((r) => setTimeout(r, 1000));
      }
    }
  }
  function open() {
    if (stopped) return;
    const url = new URL(
      "/ws/" + (host ? "host" : stage ? "stage" : "player"),
      location.href,
    );
    url.protocol = location.protocol === "https:" ? "wss:" : "ws:";
    if (player) url.searchParams.set("room", room);
    const ws = new WebSocket(url);
    socket = ws;
    ws.onopen = () => {
      if (host)
        ws.send(
          JSON.stringify({ type: "auth", token: location.hash.slice(1) }),
        );
      if (player) {
        if (token) ws.send(JSON.stringify({ type: "reconnect", token, room }));
        else ui.online = true;
      }
    };
    ws.onmessage = (e) => {
      const data = JSON.parse(e.data);
      retry = 500;
      if (data.token) {
        token = data.token;
        try {
          sessionStorage.setItem(storage, token);
        } catch {}
      }
      if (data.state) update(data.state);
      if (data.error) {
        ui.error = data.error;
        if (player && !data.state && token) {
          token = "";
          ui.view = undefined;
          try {
            sessionStorage.removeItem(storage);
          } catch {}
        }
      }
      if (player && (data.state || data.error)) {
        ui.online = true;
        if (
          data.state?.ownAnswer != null ||
          data.error ||
          data.state?.phase !== "answering"
        )
          ui.pending = false;
      }
    };
    ws.onclose = () => {
      ui.online = false;
      ui.pending = false;
      if (!stopped) {
        timeout = window.setTimeout(open, retry);
        retry = Math.min(5000, retry * 1.6);
      }
    };
  }
  onMount(() => {
    function reconnect() {
      if (desktop || stopped || document.visibilityState !== "visible") return;
      if (socket?.readyState === WebSocket.OPEN && (!player || !token)) return;
      if (socket) {
        socket.onclose = socket.onmessage = socket.onopen = null;
        socket.close();
      }
      clearTimeout(timeout);
      ui.online = false;
      ui.pending = false;
      retry = 500;
      open();
    }
    window.addEventListener("online", reconnect);
    document.addEventListener("visibilitychange", reconnect);
    if (desktop) void watch();
    else open();
    const clock = window.setInterval(() => {
      ui.now = performance.now();
    }, 100);
    return () => {
      stopped = true;
      window.removeEventListener("online", reconnect);
      document.removeEventListener("visibilitychange", reconnect);
      clearInterval(clock);
      clearTimeout(timeout);
      socket?.close();
    };
  });
  async function send(type: string, extra: Record<string, unknown> = {}) {
    if (!ui.online) return;
    ui.error = "";
    const v = ui.view;
    const payload = JSON.stringify({
      type,
      room: player ? room : v?.room,
      phase: v?.phase,
      index: v?.index,
      ...extra,
    });
    try {
      if (desktop) await bridge()!.Control(payload);
      else if (socket?.readyState === WebSocket.OPEN) {
        if (type === "answer" || type === "join") ui.pending = true;
        socket.send(payload);
      }
    } catch (e) {
      ui.error = String(e);
      ui.pending = false;
    }
  }
  async function project() {
    if (desktop) {
      try {
        await bridge()!.Stage();
      } catch (e) {
        ui.error = String(e);
      }
    } else window.open("/stage", "_blank", "noopener");
  }
  async function preview() {
    if (desktop) {
      try {
        await bridge()!.Preview();
      } catch (e) {
        ui.error = String(e);
      }
    } else if (ui.view?.link) window.open(ui.view.link, "_blank", "noopener");
  }
  return { ui, send, project, preview };
}

export const edit: Edit = async (action, id = "", version = 0, body) => {
  if (!host) throw new Error("Только для ведущего");
  const payload = JSON.stringify({ action, id, version, body });
  if (desktop) return JSON.parse(await bridge()!.Studio(payload));
  const res = await fetch("/studio", {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
      Authorization: "Bearer " + location.hash.slice(1),
    },
    body: payload,
  });
  if (!res.ok) throw new Error(await res.text());
  return res.json();
};

// Let the editor finish the last debounced SQLite write before closing Wails.
export function protectClose(flush: () => Promise<boolean>) {
  if (!desktop) return;
  const native = bridge()!;
  const runtime = (
    window as Window & {
      runtime?: {
        EventsOn: (name: string, callback: () => void) => () => void;
        Quit: () => void;
      };
    }
  ).runtime;
  if (!runtime) return;
  const unsubscribe = runtime.EventsOn("studio:close", async () => {
    if (await flush()) {
      await native.Editing(false);
      runtime.Quit();
    }
  });
  void native.Editing(true);
  return () => {
    unsubscribe();
    void native.Editing(false);
  };
}

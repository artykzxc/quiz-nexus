export class GameClock {
  private started = 0;
  private frozen: number | null = null;
  private duration = 0;
  constructor(private readonly now: () => number = () => performance.now()) {}
  start(ms: number) { if (!Number.isFinite(ms) || ms < 0) throw new Error('Invalid duration'); this.started = this.now(); this.duration = ms; this.frozen = null; }
  get paused() { return this.frozen !== null; }
  elapsed() { return Math.max(0, (this.frozen ?? this.now()) - this.started); }
  remaining() { return Math.max(0, this.duration - this.elapsed()); }
  pause() { if (this.paused || this.remaining() === 0) return false; this.frozen = this.now(); return true; }
  resume() { if (this.frozen === null) return false; this.started += Math.max(0, this.now() - this.frozen); this.frozen = null; return true; }
}

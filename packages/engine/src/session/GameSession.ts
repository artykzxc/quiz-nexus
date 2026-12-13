import { quizSchema, type Quiz } from '@nexus/protocol';
import { GameClock } from '../timing/GameClock';
export type Phase = 'lobby' | 'question' | 'answering' | 'results' | 'finished';
export type Answer = { choice: number; correct: boolean; time: number; points: number };
type Player = { name: string; score: number; answers: Map<number, Answer> };
export class GameSession {
  private state: Phase = 'lobby';
  private index = -1;
  private readonly players = new Map<string, Player>();
  private readonly quiz: Quiz;
  private readonly clock: GameClock;
  constructor(input: Quiz, now: () => number = () => performance.now(), random: () => number = Math.random, private readonly token: () => string = () => crypto.randomUUID()) {
    this.quiz = quizSchema.parse(input);
    this.clock = new GameClock(now);
    for (const q of this.quiz.questions) {
      if (!(q.shuffle ?? this.quiz.settings.shuffle_options) || q.options.length <= 2) continue;
      const order = q.options.map((_, i) => i);
      for (let i = order.length - 1; i > 0; i--) { const j = Math.floor(random() * (i + 1)); [order[i], order[j]] = [order[j]!, order[i]!]; }
      q.options = order.map(i => q.options[i]!); q.correct = order.indexOf(q.correct);
    }
  }
  get phase() { return this.state; }
  join(raw: string) {
    const name = Array.from(raw.replace(/[\p{Cc}\p{Cf}]/gu, '').trim().replace(/\s+/g, ' ')).slice(0, 20).join('');
    if (!name || this.state !== 'lobby' || this.players.size >= (this.quiz.settings.max_players ?? Infinity) || [...this.players.values()].some(p => p.name.toLowerCase() === name.toLowerCase())) return null;
    const token = this.token(); if (this.players.has(token)) throw new Error('Duplicate token');
    this.players.set(token, { name, score: 0, answers: new Map() }); return token;
  }
  reconnect(token: string) { return this.players.has(token); }
  kick(token: string) { return this.players.delete(token); }
  start() { if (this.state !== 'lobby') return false; this.advance(); return true; }
  private advance() {
    switch (this.state) {
      case 'lobby': case 'results':
        this.index++; if (this.index >= this.quiz.questions.length) { this.state = 'finished'; this.clock.start(0); break; }
        this.state = 'question'; this.clock.start(this.quiz.settings.question_time * 1000); break;
      case 'question': this.state = 'answering'; this.clock.start(this.quiz.settings.answer_time * 1000 + 300); break;
      case 'answering': this.state = 'results'; this.clock.start(5000); break;
    }
  }
  private running() { return this.state !== 'lobby' && this.state !== 'finished'; }
  tick() { if (this.running() && !this.clock.paused && this.clock.remaining() === 0) { this.advance(); return true; } return false; }
  pause() { return this.running() && this.clock.pause(); }
  resume() { return this.running() && this.clock.resume(); }
  skip() { if (!this.running()) return false; this.advance(); return true; }
  submit(token: string, choice: number) {
    const p = this.players.get(token), q = this.quiz.questions[this.index];
    if (!p || !q || this.state !== 'answering' || this.clock.paused || this.clock.remaining() === 0 || p.answers.has(this.index) || !Number.isInteger(choice) || choice < 0 || choice >= q.options.length) return false;
    const elapsed = this.clock.elapsed() / 1000, correct = choice === q.correct;
    const points = correct ? Math.max(0, Math.round(this.quiz.settings.points_correct * (this.quiz.settings.speed_bonus ? 1 - elapsed / this.quiz.settings.answer_time / 2 : 1))) : 0;
    p.score += points; p.answers.set(this.index, {choice, correct, time: Math.round(elapsed * 100) / 100, points}); return true;
  }
  leaderboard() {
    const avg = (p: Player) => { const a = [...p.answers.values()].filter(a => a.correct); return a.length ? a.reduce((s,a)=>s+a.time,0)/a.length : Infinity; };
    return [...this.players.values()].sort((a,b)=>b.score-a.score || avg(a)-avg(b) || a.name.toLowerCase().localeCompare(b.name.toLowerCase())).map((p,i)=>({place:i+1,name:p.name,score:p.score,right:[...p.answers.values()].filter(a=>a.correct).length}));
  }
  private results(i: number) {
    const q = this.quiz.questions[i]; if (!q) return null;
    const counts = q.options.map(()=>0); let fastest: {name:string;time:number} | null = null; let right=0, answered=0;
    for (const p of this.players.values()) { const a=p.answers.get(i); if (!a) continue; counts[a.choice]=(counts[a.choice]??0)+1; answered++; if(a.correct){right++; if(!fastest||a.time<fastest.time) fastest={name:p.name,time:a.time};} }
    return {index:i,text:q.question,counts,fastest,right,answered,pct:answered?Math.round(right/answered*100):null};
  }
  summary() {
    if(this.state !== 'finished') return null;
    const rows=this.quiz.questions.map((_,i)=>this.results(i)!); const graded=rows.filter(r=>r.pct!==null); const total=rows.reduce((s,r)=>s+r.answered,0);
    const fastest=rows.flatMap(r=>r.fastest?[{...r.fastest,index:r.index}]:[]).sort((a,b)=>a.time-b.time)[0]??null;
    return {players:this.players.size,accuracy:total?Math.round(rows.reduce((s,r)=>s+r.right,0)/total*100):null,hardest:[...graded].sort((a,b)=>a.pct!-b.pct!||b.answered-a.answered)[0]??null,easiest:[...graded].sort((a,b)=>b.pct!-a.pct!||b.answered-a.answered)[0]??null,fastest,per_question:rows.map(r=>({index:r.index,pct:r.pct}))};
  }
  snapshot() {
    const q=this.quiz.questions[this.index]; const reveal=this.state==='results';
    return {phase:this.state,index:this.index,total:this.quiz.questions.length,title:this.quiz.title,paused:this.running()&&this.clock.paused,remainingMs:this.running()?this.clock.remaining():0,players:[...this.players.values()].map(p=>p.name),question:q&&this.running()?{text:q.question,...(this.state==='answering'||reveal?{options:[...q.options]}:{}),...(reveal?{correct:q.correct}: {})}:null,results:reveal?this.results(this.index):null,leaderboard:reveal?this.leaderboard().slice(0,5):this.state==='finished'?this.leaderboard():[],summary:this.summary()};
  }
}

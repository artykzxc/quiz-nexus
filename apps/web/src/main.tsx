import { StrictMode, useEffect, useState } from 'react';
import { createRoot } from 'react-dom/client';
import { BrowserRouter, NavLink, Route, Routes, Link } from 'react-router-dom';
import './style.css';

const sections = [
  { path: '/', title: 'Обзор', icon: '◈', description: 'Центр управления викторинами' },
  { path: '/host', title: 'Live Arena', icon: '◎', description: 'Управление игровой сессией' },
  { path: '/studio', title: 'Quiz Studio', icon: '▤', description: 'Создание и редактирование вопросов' },
  { path: '/analytics', title: 'Analytics', icon: '▥', description: 'Результаты и статистика' },
  { path: '/player', title: 'Player', icon: '◇', description: 'Мобильный экран участника' },
];
function App() {
  const [health, setHealth] = useState('Проверка…');
  useEffect(() => {
    let active = true;
    const check = async () => {
      try {
        const response = await fetch('/api/health', { signal: AbortSignal.timeout(3000) });
        const data = await response.json();
        if (active) setHealth(response.ok && data.status === 'ok' ? 'Сервер онлайн' : 'Сервер недоступен');
      } catch { if (active) setHealth('Сервер недоступен'); }
    };
    void check();
    const timer = setInterval(check, 5000);
    return () => { active = false; clearInterval(timer); };
  }, []);
  return <div className="shell"><aside><Link className="brand" to="/"><span className="mark">N</span><span>QUIZ NEXUS<small>WORKSPACE / 02</small></span></Link><nav>{sections.map(s => <NavLink end={s.path === '/'} key={s.path} to={s.path}><span aria-hidden="true">{s.icon}</span>{s.title}</NavLink>)}</nav><div className="sidefoot">LOCAL EDITION · ALPHA</div></aside><main><header><span>Workspace / Nexus</span><span role="status" className={'status ' + (health === 'Сервер онлайн' ? 'online' : '')}>{health}</span></header><Routes><Route path="/" element={<><section className="hero"><div className="eyebrow">NEXUS / COMMAND CENTER</div><h1>Знания.<br/><em>В движении.</em></h1><p>Единое пространство для живых викторин, обучения и обратной связи.</p><Link className="primary" to="/host">Открыть Live Arena ↗</Link><div className="orbit" aria-hidden="true">N</div></section><div className="sectionhead"><h2>Рабочее пространство</h2><span>04 MODULES</span></div><div className="modules">{sections.slice(1).map((s,i) => <Link className="module" key={s.path} to={s.path}><span className="moduleicon">{s.icon}</span><small>0{i+1} / MODULE</small><h3>{s.title}</h3><p>{s.description}</p><span className="arrow">↗</span></Link>)}</div></>}/>{sections.slice(1).map(s => <Route key={s.path} path={s.path} element={<section className="placeholder"><span className="eyebrow">NEXUS / MODULE PREVIEW</span><h1>{s.title}</h1><p>{s.description}</p><p>Модуль пока в разработке. Игровая логика ещё не подключена.</p><Link className="primary" to="/">На главную</Link></section>}/>)}<Route path="*" element={<section className="placeholder"><h1>Страница не найдена</h1><Link to="/">На главную</Link></section>}/></Routes><footer>QUIZ NEXUS · 2.0 ALPHA <span>Interface foundation</span></footer></main></div>;
}
createRoot(document.getElementById('root')!).render(<StrictMode><BrowserRouter><App/></BrowserRouter></StrictMode>);

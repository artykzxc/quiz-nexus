import { Studio } from './features/studio/Studio';
import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import { BrowserRouter, NavLink, Route, Routes, Link, useLocation } from 'react-router-dom';
import { Badge } from '../../../packages/ui/src/index';
import { useTheme, themes } from './app/useTheme';
import { useHealth } from './app/useHealth';
import { sections } from './app/sections';
import { Dashboard } from './pages/Dashboard';
import '../../../packages/ui/src/tokens/colors.css';
import '../../../packages/ui/src/tokens/foundation.css';
import './style.css';
function App(){const {theme,setTheme}=useTheme();const health=useHealth();const location=useLocation();return <div className="shell"><aside><Link className="brand" to="/"><span className="mark">N</span><span>QUIZ NEXUS<small>AURA / WORKSPACE</small></span></Link><div className="nav-label">РАБОЧЕЕ ПРОСТРАНСТВО</div><nav aria-label="Основная навигация">{sections.map(s=><NavLink end={s.path==='/'} key={s.path} to={s.path}><span aria-hidden="true">{s.icon}</span>{s.title}</NavLink>)}</nav><div className="sidefoot">LOCAL EDITION<br/><span>2.0 · ALPHA</span></div></aside><main><header><span className="breadcrumb">Workspace / {sections.find(s=>s.path===location.pathname)?.title??'Nexus'}</span><div className="header-actions"><Badge role="status" className={health==='Сервер онлайн'?'online':''}><i className="status-dot"/>{health}</Badge><label className="theme-label"><span>Тема</span><select aria-label="Тема оформления" value={theme} onChange={e=>{const next=themes.find(t=>t===e.target.value);if(next)setTheme(next)}}>{themes.map(t=><option key={t} value={t}>{t==='amoled'?'AMOLED':t==='aura'?'Aura':'Ocean'}</option>)}</select></label></div></header><div className="page" key={location.pathname}><Routes><Route path="/" element={<Dashboard/>}/><Route path="/studio" element={<Studio/>}/>{sections.slice(1).filter(s=>s.path!=='/studio').map(s=><Route key={s.path} path={s.path} element={<section className="nx-card placeholder"><span className="eyebrow">NEXUS / MODULE PREVIEW</span><h1>{s.title}</h1><p>{s.description}</p><p>Модуль пока в разработке. Игровая логика ещё не подключена.</p><Link className="nx-primary" to="/">На главную</Link></section>}/>)}<Route path="*" element={<section className="nx-card"><h1>Страница не найдена</h1><Link className="nx-button" to="/">На главную</Link></section>}/></Routes></div><footer>QUIZ NEXUS · 2.0 ALPHA <span>Aura Design System</span></footer></main></div>}
createRoot(document.getElementById('root')!).render(<StrictMode><BrowserRouter><App/></BrowserRouter></StrictMode>);

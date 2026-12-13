import { useEffect, useState } from 'react';
export const themes = ['aura','ocean','amoled'] as const;
export type Theme = typeof themes[number];
export function useTheme(){const [theme,setTheme]=useState<Theme>(()=>{try{const saved=localStorage.getItem('nexus-theme');return themes.find(t=>t===saved)??'aura'}catch{return 'aura'}});useEffect(()=>{document.documentElement.dataset.theme=theme;try{localStorage.setItem('nexus-theme',theme)}catch{}},[theme]);return {theme,setTheme};}

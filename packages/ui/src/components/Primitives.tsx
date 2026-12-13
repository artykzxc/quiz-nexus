import type { ButtonHTMLAttributes, HTMLAttributes, InputHTMLAttributes } from 'react';
export function Button({className='', ...props}: ButtonHTMLAttributes<HTMLButtonElement>) { return <button type="button" className={`nx-button ${className}`} {...props}/>; }
export function Card({className='', ...props}: HTMLAttributes<HTMLElement>) { return <section className={`nx-card ${className}`} {...props}/>; }
export function Input({className='', ...props}: InputHTMLAttributes<HTMLInputElement>) { return <input className={`nx-input ${className}`} {...props}/>; }
export function Badge({className='', ...props}: HTMLAttributes<HTMLSpanElement>) { return <span className={`nx-badge ${className}`} {...props}/>; }

import React from 'react';
import { applyTheme } from '../../themes/apply';
import { apiSetTheme } from '../../api/uiprefs';
import { MoonIcon, SunIcon } from '../icons';
import text from '../../assets/text.json';

export default function ThemeToggle({ currentTheme, onChange }) {
  const isDark = currentTheme === 'dark';

  const toggle = async () => {
    const next = isDark ? 'light' : 'dark';
    applyTheme(next);
    onChange(next);
    try { await apiSetTheme(next); } catch (e) {}
  };

  return (
    <button
      onClick={toggle}
      className="relative w-12 h-7 rounded-full bg-[var(--bg-input)] border border-[var(--border)] transition-colors hover:bg-[var(--bg-hover)]"
      aria-label={isDark ? text.common.theme_to_light : text.common.theme_to_dark}
    >
      <span
        className="absolute top-0.5 left-0.5 w-5 h-5 rounded-full bg-[var(--accent)] flex items-center justify-center text-white transition-transform duration-300"
        style={{ transform: isDark ? 'translateX(0)' : 'translateX(20px)' }}
      >
        {isDark ? <MoonIcon className="w-3 h-3" /> : <SunIcon className="w-3 h-3" />}
      </span>
    </button>
  );
}
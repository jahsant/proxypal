import { getThemeById } from './index';
import { STORAGE, DEFAULT_THEME } from '../config';

export const VAR_MAP = {
  bg_base:       '--bg-base',
  bg_panel:      '--bg-panel',
  bg_input:      '--bg-input',
  bg_hover:      '--bg-hover',
  border:        '--border',
  border_strong: '--border-strong',
  text:          '--text',
  text_dim:      '--text-dim',
  accent:        '--accent',
  accent_hover:  '--accent-hover',
  danger:        '--danger',
  danger_hover:  '--danger-hover',
  success:       '--success',
};

export function applyTheme(theme) {
  const resolved = typeof theme === 'string' ? getThemeById(theme) : theme;
  if (!resolved || !resolved.vars) return;
  const root = document.documentElement;
  for (const [key, cssVar] of Object.entries(VAR_MAP)) {
    const value = resolved.vars[key];
    if (value != null) root.style.setProperty(cssVar, value);
  }
  try {
    localStorage.setItem(STORAGE.themeId, resolved.id);
    localStorage.setItem(STORAGE.themeVars, JSON.stringify(resolved.vars));
  } catch (e) {}
}

export function getStoredTheme() {
  try { return localStorage.getItem(STORAGE.themeId) || DEFAULT_THEME; } catch (e) { return DEFAULT_THEME; }
}
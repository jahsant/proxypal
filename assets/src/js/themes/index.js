import { DEFAULT_THEME } from '../config';
import dark from './dark';
import light from './light';

export const THEMES = [dark, light];

const themeMap = {};
for (const t of THEMES) themeMap[t.id] = t;

export function getThemeById(id) {
  return themeMap[id] || themeMap[DEFAULT_THEME];
}
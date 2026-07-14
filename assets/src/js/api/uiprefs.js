import { request } from './client';
import { r } from './routes';

export function apiGetPrefs() {
  return request('GET', r.uiprefs());
}

export function apiSetTheme(theme) {
  return request('PUT', r.uiprefsTheme(), { theme });
}
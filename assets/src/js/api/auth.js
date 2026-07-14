import { request } from './client';
import { r } from './routes';

export function apiLogin(username, password) {
  return request('POST', r.login(), { username, password });
}

export function apiLogout() {
  return request('POST', r.logout());
}

export async function apiMe() {
  try {
    return await request('GET', r.me());
  } catch {
    return null;
  }
}
import { request } from './client';
import { r } from './routes';

export function apiListCustomers() {
  return request('GET', r.customers());
}

export function apiCreateCustomer(username, subdomain) {
  const body = { username };
  if (subdomain) body.subdomain = subdomain;
  return request('POST', r.customers(), body);
}

export function apiDeleteCustomer(id) {
  return request('DELETE', r.customer(id));
}
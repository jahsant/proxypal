export const V1 = '/api/v1';

export const r = {
  login:           ()    => `${V1}/login`,
  logout:          ()    => `${V1}/logout`,
  me:              ()    => `${V1}/me`,
  customers:       ()    => `${V1}/customers`,
  customer:        (id)  => `${V1}/customers/${id}`,
  uiprefs:         ()    => `${V1}/uiprefs`,
  uiprefsTheme:    ()    => `${V1}/uiprefs/theme`,
};
import React, { useEffect, useState } from 'react';
import { useRouter, navigate } from './router';
import { apiMe } from './api/auth';
import { apiGetPrefs } from './api/uiprefs';
import { applyTheme, getStoredTheme } from './themes/apply';
import { ROUTES } from './config';
import Login from './components/auth/Login';
import AdminPage from './components/admin/AdminPage';

export default function App() {
  const { path } = useRouter();
  const [user, setUser] = useState(null);
  const [theme, setTheme] = useState(getStoredTheme());
  const [booting, setBooting] = useState(true);

  useEffect(() => {
    applyTheme(getStoredTheme());
  }, []);

  useEffect(() => {
    (async () => {
      const me = await apiMe();
      setUser(me);
      if (me) {
        try {
          const prefs = await apiGetPrefs();
          if (prefs && prefs.theme) {
            setTheme(prefs.theme);
            applyTheme(prefs.theme);
          }
        } catch (e) {}
      }
      setBooting(false);
    })();
  }, []);

  useEffect(() => {
    if (booting) return;
    if (!user && path !== ROUTES.login) navigate(ROUTES.login);
    if (user && (path === ROUTES.login || path === ROUTES.root)) navigate(ROUTES.admin);
  }, [booting, user, path]);

  if (booting) return null;

  if (!user) {
    return <Login onLogin={setUser} />;
  }

  return (
    <AdminPage
      user={user}
      theme={theme}
      onThemeChange={setTheme}
      onLogout={() => setUser(null)}
    />
  );
}
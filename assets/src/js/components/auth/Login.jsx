import React, { useState } from 'react';
import { apiLogin } from '../../api/auth';
import { navigate } from '../../router';
import { ROUTES } from '../../config';
import { Form, Field, Input, Button, FormError } from '../ui/Form';
import text from '../../assets/text.json';

export default function Login({ onLogin }) {
  const [username, setUsername] = useState('');
  const [password, setPassword] = useState('');
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);

  const submit = async () => {
    setError('');
    setBusy(true);
    try {
      const user = await apiLogin(username, password);
      onLogin(user);
      navigate(ROUTES.admin);
    } catch (err) {
      setError(err.message);
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="min-h-screen flex items-center justify-center p-4 animate-fade-in">
      <Form
        onSubmit={submit}
        className="w-full max-w-sm bg-[var(--bg-panel)] border border-[var(--border)] rounded-xl p-5 sm:p-6 shadow-2xl"
      >
        <h1 className="text-xl sm:text-2xl font-semibold text-[var(--text)] mb-1">{text.app.name}</h1>
        <p className="text-xs sm:text-sm text-[var(--text-dim)] mb-5 sm:mb-6">{text.login.title}</p>

        <FormError message={error} />

        <Field label={text.login.username}>
          <Input value={username} onChange={setUsername} autoFocus />
        </Field>

        <Field label={text.login.password}>
          <Input type="password" value={password} onChange={setPassword} />
        </Field>

        <Button type="submit" disabled={busy} className="w-full mt-3">
          {busy ? text.login.submitting : text.login.submit}
        </Button>
      </Form>
    </div>
  );
}
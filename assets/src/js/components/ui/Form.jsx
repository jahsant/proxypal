import React from 'react';

export function Form({ onSubmit, children, className = '' }) {
  return (
    <form
      onSubmit={(e) => { e.preventDefault(); onSubmit && onSubmit(e); }}
      className={className}
    >
      {children}
    </form>
  );
}

export function Field({ label, children }) {
  return (
    <div className="mb-3">
      {label && <label className="block text-sm text-[var(--text-dim)] mb-1">{label}</label>}
      {children}
    </div>
  );
}

export function Input({ value, onChange, type = 'text', placeholder, autoFocus, ...rest }) {
  return (
    <input
      type={type}
      value={value}
      onChange={(e) => onChange(e.target.value)}
      placeholder={placeholder}
      autoFocus={autoFocus}
      className="w-full bg-[var(--bg-input)] border border-[var(--border)] rounded-md px-3 py-2 text-[var(--text)] focus:border-[var(--accent)] outline-none"
      {...rest}
    />
  );
}

export function Button({ children, type = 'button', variant = 'primary', disabled, onClick, className = '' }) {
  const styles = {
    primary:   'bg-[var(--accent)] hover:bg-[var(--accent-hover)] text-white',
    secondary: 'bg-[var(--bg-input)] hover:bg-[var(--bg-hover)] text-[var(--text)]',
    danger:    'bg-[var(--danger)] hover:bg-[var(--danger-hover)] text-white',
    ghost:     'text-[var(--text-dim)] hover:text-[var(--text)] bg-transparent',
  };
  return (
    <button
      type={type}
      onClick={onClick}
      disabled={disabled}
      className={`px-4 py-2 rounded-md text-sm font-semibold disabled:opacity-50 transition-colors ${styles[variant] || styles.primary} ${className}`}
    >
      {children}
    </button>
  );
}

export function FormError({ message }) {
  if (!message) return null;
  return (
    <div className="bg-[var(--danger)]/10 border border-[var(--danger)]/20 rounded-md px-3 py-2 mb-3">
      <p className="text-sm text-[var(--danger)]">{message}</p>
    </div>
  );
}
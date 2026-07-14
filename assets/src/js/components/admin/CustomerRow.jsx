import React from 'react';

export default function CustomerRow({ customer, onClick }) {
  const initial = (customer.username || '?').charAt(0).toUpperCase();
  return (
    <button
      onClick={() => onClick(customer)}
      className="w-full grid grid-cols-[auto_1fr_auto] gap-3 items-center px-3 sm:px-4 py-2.5 sm:py-3 border-b border-[var(--border)] last:border-b-0 hover:bg-[var(--bg-hover)] transition-colors text-left"
    >
      <div className="w-8 h-8 sm:w-9 sm:h-9 rounded-full bg-[var(--accent)]/15 text-[var(--accent)] flex items-center justify-center font-bold text-xs sm:text-sm shrink-0">
        {initial}
      </div>
      <div className="min-w-0">
        <div className="text-sm font-medium text-[var(--text)] truncate">{customer.username}</div>
        <div className="text-xs text-[var(--text-dim)] font-mono truncate">{customer.subdomain}</div>
      </div>
      <div className="text-xs text-[var(--text-dim)] font-mono shrink-0 hidden sm:block">
        {customer.id}
      </div>
    </button>
  );
}
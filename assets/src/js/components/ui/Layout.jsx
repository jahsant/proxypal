import React from 'react';

export default function Layout({ title, subtitle, sections, activeSection, onSectionChange, sidebarFooter, children }) {
  return (
    <div className="fixed inset-0 flex flex-col sm:flex-row bg-[var(--bg-base)] text-[var(--text)]">
      <aside className="flex flex-row sm:flex-col w-full sm:w-60 bg-[var(--bg-panel)] border-b sm:border-b-0 sm:border-r border-[var(--border)] shrink-0">
        <div className="hidden sm:block px-4 py-4 border-b border-[var(--border)]">
          <span className="text-[10px] font-bold uppercase tracking-wider text-[var(--text-dim)]">{title}</span>
          {subtitle && <p className="text-xs text-[var(--text-dim)] mt-0.5 truncate">{subtitle}</p>}
        </div>

        <nav className="flex sm:flex-col flex-1 p-2 gap-1 overflow-x-auto sm:overflow-x-visible sm:overflow-y-auto">
          {sections.map((s) => {
            const active = activeSection === s.id;
            return (
              <button
                key={s.id}
                onClick={() => onSectionChange(s.id)}
                className={`flex items-center gap-2.5 px-3 py-2 rounded-lg text-left text-[13px] whitespace-nowrap shrink-0 transition-colors ${
                  active
                    ? 'bg-[var(--bg-hover)] text-[var(--text)] font-medium'
                    : 'text-[var(--text-dim)] hover:text-[var(--text)] hover:bg-[var(--bg-hover)]'
                } sm:w-full`}
              >
                <span className={active ? 'text-[var(--accent)]' : 'text-[var(--text-dim)]'}>{s.icon}</span>
                {s.label}
              </button>
            );
          })}
        </nav>

        {sidebarFooter && (
          <div className="hidden sm:block p-2 border-t border-[var(--border)]">
            {sidebarFooter}
          </div>
        )}
      </aside>

      <main className="flex-1 flex flex-col min-w-0 min-h-0 overflow-hidden">
        {children}
      </main>
    </div>
  );
}
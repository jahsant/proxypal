import React, { useEffect } from 'react';
import { FormError } from './Form';

const SIZES = { sm: 'max-w-modal-sm', md: 'max-w-modal-md' };

export default function Modal({ isOpen, onClose, children, size = 'md' }) {
  useEffect(() => {
    if (!isOpen) return;
    const onKey = (e) => { if (e.key === 'Escape') onClose(); };
    document.addEventListener('keydown', onKey);
    return () => document.removeEventListener('keydown', onKey);
  }, [isOpen, onClose]);

  if (!isOpen) return null;

  return (
    <div
      className="fixed inset-0 bg-black/70 flex items-center justify-center z-50 p-4 animate-modal-backdrop"
      onClick={onClose}
    >
      <div
        className={`relative bg-[var(--bg-panel)] border border-[var(--border)] rounded-xl shadow-2xl w-full overflow-hidden animate-modal-pop ${SIZES[size] || SIZES.md}`}
        onClick={(e) => e.stopPropagation()}
      >
        <div className="px-4 sm:px-6 pt-4 sm:pt-5 pb-3 sm:pb-4">{children}</div>
      </div>
    </div>
  );
}

export function ModalHeader({ title, subtitle }) {
  return (
    <div className="mb-4">
      <h3 className="text-lg font-semibold text-[var(--text)]">{title}</h3>
      {subtitle && <p className="text-sm text-[var(--text-dim)] mt-1">{subtitle}</p>}
    </div>
  );
}

export function ModalActions({ children }) {
  return (
    <div className="flex gap-2 mt-4 pt-3 border-t border-[var(--border)]">
      {children}
    </div>
  );
}

export { FormError as ModalError };
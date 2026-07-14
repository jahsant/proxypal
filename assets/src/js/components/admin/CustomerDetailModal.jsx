import React, { useState } from 'react';
import Modal, { ModalHeader, ModalActions } from '../ui/Modal';
import { Button } from '../ui/Form';
import { CopyIcon, TrashIcon } from '../icons';
import { COPY_FLASH_MS } from '../../config';
import text from '../../assets/text.json';

function Row({ label, value, mono, action }) {
  return (
    <div className="flex flex-col sm:flex-row sm:items-baseline sm:justify-between gap-1 sm:gap-3 py-2.5 border-b border-[var(--border)] last:border-b-0">
      <span className="text-[10px] font-bold uppercase tracking-wider text-[var(--text-dim)] shrink-0">{label}</span>
      <div className="flex items-center gap-2 min-w-0 sm:justify-end">
        <span className={`text-[12px] text-[var(--text)] sm:text-right break-all ${mono ? 'font-mono' : ''}`}>{value ?? '—'}</span>
        {action}
      </div>
    </div>
  );
}

export default function CustomerDetailModal({ customer, isOpen, onClose, onDelete }) {
  const [copied, setCopied] = useState(false);

  if (!customer) return null;

  const copy = async () => {
    try {
      await navigator.clipboard.writeText(customer.token);
      setCopied(true);
      setTimeout(() => setCopied(false), COPY_FLASH_MS);
    } catch (e) {}
  };

  const handleDelete = async () => {
    if (!window.confirm(text.modal_detail.delete_confirm)) return;
    await onDelete(customer.id);
    onClose();
  };

  const created = customer.created_at
    ? new Date(customer.created_at * 1000).toLocaleString()
    : '—';

  return (
    <Modal isOpen={isOpen} onClose={onClose} size="md">
      <ModalHeader title={text.modal_detail.title} subtitle={customer.username} />

      <div className="rounded-lg bg-[var(--bg-input)] p-3 mb-4">
        <Row label={text.customer.field_username} value={customer.username} />
        <Row label={text.customer.field_subdomain} value={customer.subdomain} mono />
        <Row
          label={text.customer.field_token}
          value={copied ? text.customer.copied : customer.token}
          mono
          action={
            <button
              onClick={copy}
              className="text-[var(--text-dim)] hover:text-[var(--text)] transition-colors"
              aria-label={text.customer.copy_token}
            >
              <CopyIcon className="w-3.5 h-3.5" />
            </button>
          }
        />
        <Row label={text.customer.field_created} value={created} />
      </div>

      <ModalActions>
        <Button variant="secondary" onClick={onClose} className="flex-1">
          {text.modal_detail.close}
        </Button>
        <Button variant="danger" onClick={handleDelete} className="flex items-center justify-center gap-2">
          <TrashIcon className="w-3.5 h-3.5" />
          {text.customer.delete}
        </Button>
      </ModalActions>
    </Modal>
  );
}
import React, { useEffect, useState } from 'react';
import Modal, { ModalHeader, ModalActions, ModalError } from '../ui/Modal';
import { Field, Input, Button } from '../ui/Form';
import { apiCreateCustomer } from '../../api/customers';
import text from '../../assets/text.json';

export default function CreateCustomerModal({ isOpen, onClose, onCreated }) {
  const [username, setUsername] = useState('');
  const [subdomain, setSubdomain] = useState('');
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    if (!isOpen) { setUsername(''); setSubdomain(''); setError(''); }
  }, [isOpen]);

  const submit = async () => {
    setError('');
    setBusy(true);
    try {
      const created = await apiCreateCustomer(username, subdomain);
      onCreated(created);
    } catch (err) {
      setError(err.message);
    } finally {
      setBusy(false);
    }
  };

  return (
    <Modal isOpen={isOpen} onClose={onClose} size="sm">
      <ModalHeader title={text.modal_create.title} subtitle={text.modal_create.subtitle} />
      <ModalError message={error} />

      <Field label={text.modal_create.username_label}>
        <Input value={username} onChange={setUsername} autoFocus />
      </Field>

      <Field label={text.modal_create.subdomain_label}>
        <Input value={subdomain} onChange={setSubdomain} placeholder={text.modal_create.subdomain_placeholder} />
      </Field>

      <ModalActions>
        <Button variant="secondary" onClick={onClose} disabled={busy} className="flex-1">
          {text.modal_create.cancel}
        </Button>
        <Button onClick={submit} disabled={busy} className="flex-1">
          {busy ? text.modal_create.submitting : text.modal_create.submit}
        </Button>
      </ModalActions>
    </Modal>
  );
}
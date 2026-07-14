import React, { useEffect, useState } from 'react';
import { apiLogout } from '../../api/auth';
import { apiListCustomers, apiDeleteCustomer } from '../../api/customers';
import { navigate } from '../../router';
import { ROUTES } from '../../config';
import { Button } from '../ui/Form';
import { CustomersIcon, PlusIcon, LogoutIcon } from '../icons';
import Layout from '../ui/Layout';
import ThemeToggle from '../ui/ThemeToggle';
import CustomerRow from './CustomerRow';
import CustomerDetailModal from './CustomerDetailModal';
import CreateCustomerModal from './CreateCustomerModal';
import text from '../../assets/text.json';

const SECTION_CUSTOMERS = 'customers';

export default function AdminPage({ user, theme, onThemeChange, onLogout }) {
  const [customers, setCustomers] = useState([]);
  const [loading, setLoading] = useState(true);
  const [showCreate, setShowCreate] = useState(false);
  const [selected, setSelected] = useState(null);
  const [section, setSection] = useState(SECTION_CUSTOMERS);

  const load = async () => {
    setLoading(true);
    try {
      const list = await apiListCustomers();
      setCustomers(list || []);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { load(); }, []);

  const handleLogout = async () => {
    try { await apiLogout(); } catch (e) {}
    onLogout();
    navigate(ROUTES.login);
  };

  const handleDelete = async (id) => {
    try {
      await apiDeleteCustomer(id);
      await load();
    } catch (err) {
      alert(err.message);
    }
  };

  const sections = [
    { id: SECTION_CUSTOMERS, label: text.admin.section_customers, icon: <CustomersIcon className="w-4 h-4" /> },
  ];

  const sidebarFooter = (
    <div className="flex flex-col gap-1.5">
      <div className="flex items-center justify-between px-2">
        <span className="text-xs text-[var(--text-dim)]">{user?.username}</span>
        <ThemeToggle currentTheme={theme} onChange={onThemeChange} />
      </div>
      <button
        onClick={handleLogout}
        className="w-full flex items-center gap-2.5 px-3 py-2 rounded-lg text-left text-[13px] text-[var(--text-dim)] hover:text-[var(--text)] hover:bg-[var(--bg-hover)] transition-colors"
      >
        <LogoutIcon className="w-4 h-4" />
        {text.common.logout}
      </button>
    </div>
  );

  return (
    <div className="animate-fade-in">
      <Layout
        title={text.app.name}
        subtitle={text.app.tagline}
        sections={sections}
        activeSection={section}
        onSectionChange={setSection}
        sidebarFooter={sidebarFooter}
      >
        <div className="flex items-center justify-between gap-3 px-4 sm:px-6 py-3 sm:py-4 border-b border-[var(--border)]">
          <h2 className="text-sm sm:text-base font-semibold text-[var(--text)] truncate">{text.admin.section_customers}</h2>
          <div className="flex items-center gap-2 shrink-0 sm:hidden">
            <ThemeToggle currentTheme={theme} onChange={onThemeChange} />
            <button
              onClick={handleLogout}
              className="p-2 rounded-lg text-[var(--text-dim)] hover:text-[var(--text)] hover:bg-[var(--bg-hover)] transition-colors"
              aria-label={text.common.logout}
            >
              <LogoutIcon className="w-4 h-4" />
            </button>
          </div>
          <Button onClick={() => setShowCreate(true)} className="flex items-center gap-2 shrink-0">
            <PlusIcon className="w-3.5 h-3.5" />
            <span className="hidden sm:inline">{text.admin.create}</span>
          </Button>
        </div>

        <div className="flex-1 overflow-y-auto p-4 sm:p-6">
          {loading ? (
            <p className="text-[var(--text-dim)] text-sm">{text.admin.loading}</p>
          ) : customers.length === 0 ? (
            <p className="text-[var(--text-dim)] text-sm">{text.admin.empty}</p>
          ) : (
            <div className="bg-[var(--bg-panel)] border border-[var(--border)] rounded-xl overflow-hidden">
              {customers.map((c) => (
                <CustomerRow key={c.id} customer={c} onClick={setSelected} />
              ))}
            </div>
          )}
        </div>
      </Layout>

      <CreateCustomerModal
        isOpen={showCreate}
        onClose={() => setShowCreate(false)}
        onCreated={(created) => { setShowCreate(false); load(); if (created) setSelected(created); }}
      />

      <CustomerDetailModal
        customer={selected}
        isOpen={!!selected}
        onClose={() => setSelected(null)}
        onDelete={handleDelete}
      />
    </div>
  );
}
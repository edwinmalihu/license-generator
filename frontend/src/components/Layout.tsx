import { NavLink, Outlet, useNavigate } from 'react-router-dom';
import { useAuth } from '../lib/auth';
import { LayoutDashboard, Key, PlusCircle, History, LogOut, Shield } from 'lucide-react';

const navItems = [
  { to: '/', label: 'Dashboard', icon: LayoutDashboard },
  { to: '/licenses', label: 'Licenses', icon: Key },
  { to: '/generate', label: 'Generate', icon: PlusCircle },
  { to: '/history', label: 'History', icon: History },
];

export default function Layout() {
  const { admin, logout } = useAuth();
  const navigate = useNavigate();

  const handleLogout = () => {
    logout();
    navigate('/login');
  };

  return (
    <div style={{ display: 'flex', minHeight: '100vh', background: '#f1f5f9' }}>
      <aside style={{
        width: 240, background: '#0f172a', color: '#e2e8f0', display: 'flex',
        flexDirection: 'column', padding: '24px 0', flexShrink: 0,
      }}>
        <div style={{ padding: '0 24px 24px', borderBottom: '1px solid #1e293b', display: 'flex', alignItems: 'center', gap: 10 }}>
          <Shield size={24} color="#38bdf8" />
          <span style={{ fontWeight: 700, fontSize: 16 }}>License Admin</span>
        </div>

        <nav style={{ flex: 1, padding: '16px 0' }}>
          {navItems.map(item => (
            <NavLink
              key={item.to}
              to={item.to}
              end={item.to === '/'}
              style={({ isActive }) => ({
                display: 'flex', alignItems: 'center', gap: 10, padding: '10px 24px',
                color: isActive ? '#38bdf8' : '#94a3b8', textDecoration: 'none',
                background: isActive ? '#1e293b' : 'transparent', borderRight: isActive ? '3px solid #38bdf8' : '3px solid transparent',
                fontSize: 14, fontWeight: 500,
              })}
            >
              <item.icon size={18} />
              {item.label}
            </NavLink>
          ))}
        </nav>

        <div style={{ padding: '16px 24px', borderTop: '1px solid #1e293b' }}>
          <div style={{ fontSize: 13, color: '#64748b', marginBottom: 8 }}>{admin?.username}</div>
          <button
            onClick={handleLogout}
            style={{
              display: 'flex', alignItems: 'center', gap: 8, padding: '8px 12px',
              background: '#1e293b', color: '#94a3b8', border: '1px solid #334155',
              borderRadius: 6, cursor: 'pointer', fontSize: 13, width: '100%',
            }}
          >
            <LogOut size={16} />
            Logout
          </button>
        </div>
      </aside>

      <main style={{ flex: 1, padding: 32, overflow: 'auto' }}>
        <Outlet />
      </main>
    </div>
  );
}

import { useState } from 'react';
import { useAuth } from '../lib/auth';
import { api } from '../lib/api';
import { Copy, Check } from 'lucide-react';

interface GeneratedKey {
  key: string;
  tier: string;
  client_name: string;
}

export default function GeneratePage() {
  const { token } = useAuth();
  const [tier, setTier] = useState('enterprise');
  const [count, setCount] = useState(1);
  const [clientName, setClientName] = useState('');
  const [keys, setKeys] = useState<GeneratedKey[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [copied, setCopied] = useState<string | null>(null);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    setLoading(true);
    try {
      const res = await api<{ data: { keys: GeneratedKey[] } }>('/api/admin/licenses/generate', {
        method: 'POST',
        body: JSON.stringify({ tier, count, client_name: clientName }),
        token,
      });
      setKeys(res.data.keys);
    } catch (err: any) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  };

  const copyAll = () => {
    navigator.clipboard.writeText(keys.map(k => k.key).join('\n'));
    setCopied('all');
    setTimeout(() => setCopied(null), 2000);
  };

  return (
    <div>
      <h1 style={{ fontSize: 24, fontWeight: 700, color: '#0f172a', marginBottom: 24 }}>Generate Keys</h1>

      <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 24 }}>
        <div style={{ background: '#fff', borderRadius: 10, padding: 24, boxShadow: '0 1px 3px rgba(0,0,0,0.08)' }}>
          <form onSubmit={handleSubmit}>
            <div style={{ marginBottom: 16 }}>
              <label style={{ display: 'block', fontSize: 13, fontWeight: 600, color: '#374151', marginBottom: 6 }}>Tier</label>
              <select value={tier} onChange={e => { setTier(e.target.value); if (e.target.value === 'trial') setCount(1); }}
                style={{ width: '100%', padding: '10px 12px', border: '1px solid #d1d5db', borderRadius: 8, fontSize: 14, outline: 'none', boxSizing: 'border-box' }}>
                <option value="enterprise">Enterprise (1 year)</option>
                <option value="trial">Trial (7 days)</option>
              </select>
              {tier === 'trial' && <p style={{ fontSize: 12, color: '#94a3b8', marginTop: 4 }}>Trial key always generates 1 key</p>}
            </div>

            <div style={{ marginBottom: 16 }}>
              <label style={{ display: 'block', fontSize: 13, fontWeight: 600, color: '#374151', marginBottom: 6 }}>Count</label>
              <input type="number" min={1} max={100} value={count} onChange={e => setCount(Number(e.target.value))}
                disabled={tier === 'trial'}
                style={{ width: '100%', padding: '10px 12px', border: '1px solid #d1d5db', borderRadius: 8, fontSize: 14, outline: 'none', boxSizing: 'border-box', opacity: tier === 'trial' ? 0.5 : 1 }} />
            </div>

            <div style={{ marginBottom: 20 }}>
              <label style={{ display: 'block', fontSize: 13, fontWeight: 600, color: '#374151', marginBottom: 6 }}>Client Name</label>
              <input type="text" value={clientName} onChange={e => setClientName(e.target.value)} placeholder="e.g. SMA Negeri 1 Jakarta"
                style={{ width: '100%', padding: '10px 12px', border: '1px solid #d1d5db', borderRadius: 8, fontSize: 14, outline: 'none', boxSizing: 'border-box' }} />
            </div>

            {error && (
              <div style={{ padding: '10px 14px', background: '#fef2f2', color: '#dc2626', borderRadius: 8, fontSize: 13, marginBottom: 16 }}>{error}</div>
            )}

            <button type="submit" disabled={loading}
              style={{
                width: '100%', padding: '11px 16px', background: '#3b82f6', color: '#fff',
                border: 'none', borderRadius: 8, fontSize: 14, fontWeight: 600,
                cursor: loading ? 'not-allowed' : 'pointer', opacity: loading ? 0.7 : 1,
              }}>
              {loading ? 'Generating...' : `Generate ${count} Key${count > 1 ? 's' : ''}`}
            </button>
          </form>
        </div>

        <div style={{ background: '#fff', borderRadius: 10, padding: 24, boxShadow: '0 1px 3px rgba(0,0,0,0.08)' }}>
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 16 }}>
            <h2 style={{ fontSize: 16, fontWeight: 600, color: '#0f172a', margin: 0 }}>Generated Keys</h2>
            {keys.length > 0 && (
              <button onClick={copyAll}
                style={{ display: 'flex', alignItems: 'center', gap: 6, padding: '6px 12px', border: '1px solid #d1d5db', borderRadius: 6, background: '#fff', cursor: 'pointer', fontSize: 12 }}>
                {copied === 'all' ? <Check size={14} color="#16a34a" /> : <Copy size={14} />}
                {copied === 'all' ? 'Copied!' : 'Copy All'}
              </button>
            )}
          </div>

          {keys.length === 0 ? (
            <div style={{ padding: 40, textAlign: 'center', color: '#94a3b8', fontSize: 14 }}>
              No keys generated yet. Use the form to generate keys.
            </div>
          ) : (
            <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
              {keys.map(k => (
                <div key={k.key} style={{
                  display: 'flex', justifyContent: 'space-between', alignItems: 'center',
                  padding: '10px 14px', background: '#f8fafc', borderRadius: 8, border: '1px solid #e2e8f0',
                }}>
                  <code style={{ fontSize: 13, color: '#0f172a' }}>{k.key}</code>
                  <button onClick={() => { navigator.clipboard.writeText(k.key); setCopied(k.key); setTimeout(() => setCopied(null), 2000); }}
                    style={{ background: 'none', border: 'none', cursor: 'pointer', padding: 4 }}>
                    {copied === k.key ? <Check size={14} color="#16a34a" /> : <Copy size={14} color="#94a3b8" />}
                  </button>
                </div>
              ))}
            </div>
          )}
        </div>
      </div>
    </div>
  );
}

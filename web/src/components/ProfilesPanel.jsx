import { useEffect, useState } from 'preact/hooks';
import { Plus, Pencil, Trash2, Star, StarOff, Save, X } from 'lucide-preact';
import { api } from '../api.js';

// Built-in starting point for a brand-new profile: nothing but a light
// silence cut (denoise, speed change, resize and bitrate all off).
const NEW_PARAMS = { margin: '0.2s', speed: 1, scalePct: 0, bitrateKbps: 0, lockAspect: true, skipDenoise: true, skipSilence: false };

function summarize(p = {}) {
  const parts = [];
  parts.push(p.skipSilence ? 'keep silence' : `cut silence (margin ${p.margin || '0.2s'})`);
  if (p.speed && p.speed !== 1) parts.push(`${p.speed}x speed`);
  if (!p.skipDenoise) parts.push('denoise');
  if (p.scalePct > 0 && p.scalePct < 100) parts.push(`${p.scalePct}% size`);
  if (p.bitrateKbps) parts.push(`${p.bitrateKbps} kbps`);
  return parts.join(' · ');
}

function Switch({ on, onClick }) {
  return (
    <button type="button" role="switch" aria-checked={on} onClick={onClick} class="switch shrink-0">
      <span class="switch-thumb" />
    </button>
  );
}

function Row({ title, desc, on, onToggle, children }) {
  return (
    <div class="space-y-2">
      <div class="flex items-start justify-between gap-3">
        <div>
          <div class="text-sm text-slate-200">{title}</div>
          <div class="text-xs text-slate-500">{desc}</div>
        </div>
        <Switch on={on} onClick={onToggle} />
      </div>
      {on && children}
    </div>
  );
}

// ProfileForm edits one profile's name and params with an independent
// on/off switch per stage (same model as an edit cell). "Off" stores the
// neutral value (1x speed, 0% scale, 0 kbps) so profiles stay compatible
// with the CLI/MCP shapes.
function ProfileForm({ initial, onSave, onCancel }) {
  const p = initial.params;
  const [name, setName] = useState(initial.name);
  const [cutSilence, setCutSilence] = useState(!p.skipSilence);
  const [margin, setMargin] = useState(p.margin || '0.2s');
  const [speedOn, setSpeedOn] = useState(Number(p.speed || 1) !== 1);
  const [speed, setSpeed] = useState(Number(p.speed) > 0 && Number(p.speed) !== 1 ? p.speed : 1.5);
  const [denoise, setDenoise] = useState(!p.skipDenoise);
  const [resizeOn, setResizeOn] = useState(p.scalePct > 0 && p.scalePct < 100);
  const [scale, setScale] = useState(p.scalePct > 0 && p.scalePct < 100 ? p.scalePct : 50);
  const [bitrateOn, setBitrateOn] = useState(!!p.bitrateKbps);
  const [bitrate, setBitrate] = useState(p.bitrateKbps || 4000);
  const [error, setError] = useState('');

  const submit = async () => {
    setError('');
    if (!name.trim()) return setError('Name is required');
    try {
      await onSave(name.trim(), {
        margin: margin || '0.2s',
        speed: speedOn ? Number(speed) || 1 : 1,
        scalePct: resizeOn ? Number(scale) || 0 : 0,
        bitrateKbps: bitrateOn ? Number(bitrate) || 0 : 0,
        lockAspect: p.lockAspect !== false,
        skipDenoise: !denoise,
        skipSilence: !cutSilence,
      });
    } catch (e) {
      setError(e.message || String(e));
    }
  };

  return (
    <div class="card p-4 space-y-4">
      <div>
        <label class="label">Profile name</label>
        <input class="input" value={name} onInput={(e) => setName(e.currentTarget.value)} />
      </div>
      <Row title="Cut silence" desc="Remove silent stretches. Off keeps all footage." on={cutSilence} onToggle={() => setCutSilence(!cutSilence)}>
        <label class="label">Margin</label>
        <input class="input" value={margin} onInput={(e) => setMargin(e.currentTarget.value)} />
      </Row>
      <Row title="Change speed" desc="Independent of silence cutting." on={speedOn} onToggle={() => setSpeedOn(!speedOn)}>
        <input class="input" type="number" step="0.05" min="0.5" max="4" value={speed} onInput={(e) => setSpeed(e.currentTarget.value)} />
      </Row>
      <Row title="Denoise" desc="DeepFilterNet noise removal. Slowest stage." on={denoise} onToggle={() => setDenoise(!denoise)} />
      <Row title="Resize" desc="Scale as a percentage of each source's resolution." on={resizeOn} onToggle={() => setResizeOn(!resizeOn)}>
        <div class="flex items-center gap-2">
          <input class="input w-24" type="number" min="1" max="99" value={scale} onInput={(e) => setScale(e.currentTarget.value)} />
          <span class="text-sm text-slate-400">% of original</span>
        </div>
      </Row>
      <Row title="Bitrate" desc="Re-encode at a target video bitrate." on={bitrateOn} onToggle={() => setBitrateOn(!bitrateOn)}>
        <div class="flex items-center gap-2">
          <input class="input w-28" type="number" min="1" value={bitrate} onInput={(e) => setBitrate(e.currentTarget.value)} />
          <span class="text-sm text-slate-400">kbps</span>
        </div>
      </Row>
      {error && <p class="text-sm text-red-400">{error}</p>}
      <div class="flex gap-2">
        <button class="btn-primary" onClick={submit}>
          <Save size={14} /> Save
        </button>
        <button class="btn-secondary" onClick={onCancel}>
          <X size={14} /> Cancel
        </button>
      </div>
    </div>
  );
}

export function ProfilesPanel() {
  const [profiles, setProfiles] = useState(null);
  const [editing, setEditing] = useState(null); // profile id, or 'new'
  const [error, setError] = useState('');

  const refresh = () =>
    api
      .listProfiles()
      .then(setProfiles)
      .catch((e) => setError(e.message));
  useEffect(() => {
    refresh();
  }, []);

  const act = (fn) => async () => {
    setError('');
    try {
      await fn();
      await refresh();
    } catch (e) {
      setError(e.message || String(e));
    }
  };

  if (!profiles) return <p class="text-sm text-slate-500">Loading...</p>;

  return (
    <div class="space-y-4">
      <div class="flex items-center justify-between">
        <div>
          <h2 class="text-lg font-semibold">Profiles</h2>
          <p class="text-sm text-slate-500">
            Reusable sets of edit options. The default profile pre-fills every new edit cell (and{' '}
            <code class="text-slate-400">vidpolish process</code> when no flags are given).
          </p>
        </div>
        {editing !== 'new' && (
          <button class="btn-primary" onClick={() => setEditing('new')}>
            <Plus size={14} /> New profile
          </button>
        )}
      </div>
      {error && <p class="text-sm text-red-400">{error}</p>}

      {editing === 'new' && (
        <ProfileForm
          initial={{ name: '', params: NEW_PARAMS }}
          onCancel={() => setEditing(null)}
          onSave={async (name, params) => {
            await api.createProfile(name, params);
            setEditing(null);
            await refresh();
          }}
        />
      )}

      {profiles.length === 0 && editing !== 'new' && (
        <p class="text-sm text-slate-500">No profiles yet. Create one, or use "Save as profile" on an edit cell.</p>
      )}

      {profiles.map((p) =>
        editing === p.id ? (
          <ProfileForm
            key={p.id}
            initial={{ name: p.name, params: p.params || NEW_PARAMS }}
            onCancel={() => setEditing(null)}
            onSave={async (name, params) => {
              await api.updateProfile(p.id, { name, params });
              setEditing(null);
              await refresh();
            }}
          />
        ) : (
          <div key={p.id} class="card p-4 flex items-center gap-3">
            <div class="flex-1 min-w-0">
              <div class="flex items-center gap-2">
                <span class="font-medium text-slate-100 truncate">{p.name}</span>
                {p.isDefault && <span class="badge bg-cyan-950 text-cyan-300">Default</span>}
              </div>
              <div class="text-xs text-slate-500 truncate">{summarize(p.params)}</div>
            </div>
            <button
              class="btn-secondary"
              title={p.isDefault ? 'Stop using as default' : 'Use for every new edit cell'}
              onClick={act(() => api.setDefaultProfile(p.id, !p.isDefault))}
            >
              {p.isDefault ? <StarOff size={14} /> : <Star size={14} />}
              {p.isDefault ? 'Clear default' : 'Make default'}
            </button>
            <button class="text-slate-500 hover:text-cyan-400 p-1" title="Edit" onClick={() => setEditing(p.id)}>
              <Pencil size={15} />
            </button>
            <button
              class="text-slate-500 hover:text-red-400 p-1"
              title="Delete"
              onClick={act(async () => {
                if (confirm(`Delete profile "${p.name}"?`)) await api.deleteProfile(p.id);
              })}
            >
              <Trash2 size={15} />
            </button>
          </div>
        )
      )}
    </div>
  );
}

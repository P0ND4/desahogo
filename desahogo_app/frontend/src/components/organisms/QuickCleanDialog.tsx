import {useState} from 'react'
import type {CleanPreview, CleanResult} from '../../lib/types'
import {formatBytes, formatCount, shortenPath} from '../../lib/format'
import {Button} from '../atoms/Button'
import {Icon} from '../atoms/Icon'

export type CleanPhase = 'loading' | 'preview' | 'running' | 'done'

interface QuickCleanDialogProps {
  phase: CleanPhase
  preview: CleanPreview | null
  selected: Set<string>
  result: CleanResult | null
  home: string
  error: string | null
  onToggle: (id: string) => void
  onRun: () => void
  onEmptyTrash: () => void
  onClose: () => void
}

export function QuickCleanDialog(props: QuickCleanDialogProps) {
  const {phase, preview, selected, result, home, error, onToggle, onRun, onEmptyTrash, onClose} = props
  const [confirmEmpty, setConfirmEmpty] = useState(false)
  const selectedBytes = preview?.targets.filter(t => selected.has(t.id)).reduce((s, t) => s + t.bytes, 0) ?? 0

  return (
    <div className="fixed inset-0 z-40 grid place-items-center bg-black/50 backdrop-blur-sm">
      <div className="w-[560px] max-h-[86vh] flex flex-col rounded-3xl bg-surface ring-1 ring-white/10 shadow-2xl">
        <div className="flex items-start gap-4 px-6 pt-6">
          <div className="size-11 rounded-2xl gradient-bg grid place-items-center text-white glow shrink-0">
            <Icon name="broom" size={22}/>
          </div>
          <div className="flex-1">
            <h2 className="text-lg font-semibold">Quick clean</h2>
            <p className="text-sm text-muted mt-0.5">
              Only data apps rebuild on their own. Everything goes to the Trash, so you can still restore it.
            </p>
          </div>
          <button onClick={onClose} className="no-drag text-muted hover:text-text cursor-default" title="Close">
            <Icon name="close"/>
          </button>
        </div>

        <div className="flex-1 overflow-y-auto scrollbar-thin px-6 py-5">
          {phase === 'loading' && <div className="py-14 text-center text-sm text-muted">Measuring what can be freed…</div>}

          {(phase === 'preview' || phase === 'running') && preview && (
            <ul className="space-y-1.5">
              {preview.targets.map(t => {
                const empty = t.items === 0
                const on = selected.has(t.id)
                return (
                  <li key={t.id}>
                    <label className={`no-drag flex items-center gap-3 rounded-2xl px-3 py-2.5 transition-colors
                      ${empty ? 'opacity-40' : 'hover:bg-white/[0.04]'}`}>
                      <input type="checkbox" className="accent-[#9B72CB] size-4" checked={on} disabled={empty || phase === 'running'}
                             onChange={() => onToggle(t.id)}/>
                      <div className="flex-1 min-w-0">
                        <div className="text-sm">{t.name}</div>
                        <div className="text-xs text-muted truncate">{t.description} · {shortenPath(t.path, home)}</div>
                      </div>
                      <span className="text-sm tabular-nums">{formatBytes(t.bytes)}</span>
                    </label>
                  </li>
                )
              })}
            </ul>
          )}

          {phase === 'done' && result && (
            <div className="py-6 text-center">
              <div className="text-sm text-muted">Moved to the Trash</div>
              <div className="text-5xl font-semibold gradient-text mt-2 tabular-nums">{formatBytes(result.movedBytes)}</div>
              <div className="text-sm text-muted mt-2">{formatCount(result.movedItems)} items</div>
              {result.failures.length > 0 && (
                <p className="text-xs text-muted mt-4">
                  {result.failures.length} items were skipped because they are in use or protected by macOS.
                </p>
              )}
              <div className="mt-6 rounded-2xl bg-surface-2/70 px-4 py-3 text-sm text-left flex items-center gap-3">
                <Icon name="trash" className="text-muted shrink-0"/>
                <span className="flex-1 text-muted">
                  The space is freed when the Trash is emptied. This deletes its contents permanently.
                </span>
                <Button size="sm" variant={confirmEmpty ? 'danger' : 'secondary'}
                        onClick={() => (confirmEmpty ? onEmptyTrash() : setConfirmEmpty(true))}>
                  {confirmEmpty ? 'Yes, empty it' : 'Empty Trash'}
                </Button>
              </div>
            </div>
          )}

          {error && <p className="text-pink text-sm mt-3">{error}</p>}
        </div>

        <div className="flex items-center gap-3 px-6 py-4 border-t border-white/5">
          {phase === 'done' ? (
            <>
              <div className="flex-1"/>
              <Button variant="secondary" onClick={onClose}>Done</Button>
            </>
          ) : (
            <>
              <div className="flex-1 text-sm">
                <span className="text-muted">Selected </span>
                <span className="font-semibold tabular-nums">{formatBytes(selectedBytes)}</span>
              </div>
              <Button variant="ghost" onClick={onClose}>Cancel</Button>
              <Button variant="primary" icon="broom" onClick={onRun}
                      disabled={phase !== 'preview' || selected.size === 0 || selectedBytes === 0}>
                {phase === 'running' ? 'Cleaning…' : 'Move to Trash'}
              </Button>
            </>
          )}
        </div>
      </div>
    </div>
  )
}

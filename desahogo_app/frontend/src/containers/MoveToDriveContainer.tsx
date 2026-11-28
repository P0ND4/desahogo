import {useCallback} from 'react'
import {moveErrorKey, type MoveCandidate} from '../lib/move'
import type {MoveResult} from '../lib/types'
import {useI18n} from '../i18n/I18nProvider'
import {useMoveToDrive} from '../hooks/useMoveToDrive'
import {MoveToDriveDialog} from '../components/organisms/MoveToDriveDialog'

interface MoveToDriveContainerProps {
  items: MoveCandidate[]
  home: string
  /** Called once items moved (their originals are in the Trash). */
  onMoved: (result: MoveResult, volumeName: string) => void
  onClose: () => void
}

/** The "Move to external drive…" action: drive choice, verified copy and result. */
export function MoveToDriveContainer({items, home, onMoved, onClose}: MoveToDriveContainerProps) {
  const {t} = useI18n()
  const move = useMoveToDrive(items, useCallback((r: MoveResult) => {
    onMoved(r, r.volume.split('/').pop() ?? r.volume)
  }, [onMoved]))
  const raw = move.error ?? ''
  const key = moveErrorKey(raw)
  return (
    <MoveToDriveDialog items={items} home={home} stage={move.stage} volumes={move.volumes} selected={move.selected}
                       progress={move.progress} result={move.result} error={key ? t(key) : raw || t('errors.generic')}
                       onSelect={move.setSelected} onStart={m => void move.start(m)} onStop={move.cancel}
                       onReload={() => void move.reload()} onClose={onClose}/>
  )
}

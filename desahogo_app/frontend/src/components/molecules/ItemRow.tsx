import {useState} from 'react'
import type {Item} from '../../lib/types'
import {formatBytes, formatCount, percentOf, shortenPath} from '../../lib/format'
import {Icon} from '../atoms/Icon'
import {Bar} from '../atoms/Bar'

interface ItemRowProps {
  item: Item
  max: number
  home: string
  color: string
  onReveal: (path: string) => void
  onTrash: (path: string) => void
}

export function ItemRow({item, max, home, color, onReveal, onTrash}: ItemRowProps) {
  const [confirming, setConfirming] = useState(false)

  return (
    <div className="group flex items-center gap-3 px-3 py-2.5 rounded-xl hover:bg-white/[0.04]"
         onMouseLeave={() => setConfirming(false)}>
      <div className="size-9 rounded-xl bg-surface-2 grid place-items-center text-muted shrink-0">
        <Icon name={item.isGroup ? 'folder' : 'file'} size={17}/>
      </div>
      <div className="flex-1 min-w-0">
        <div className="flex items-baseline gap-2">
          <span className="truncate text-sm">{item.name}</span>
          {item.isGroup && <span className="text-xs text-muted shrink-0">{formatCount(item.files)} files</span>}
        </div>
        <div className="truncate text-xs text-muted/80 select-text" title={item.path}>
          {shortenPath(item.path, home)}
        </div>
        <div className="mt-1.5 max-w-[560px]"><Bar percent={percentOf(item.bytes, max)} color={color} height={3}/></div>
      </div>
      <span className="text-sm tabular-nums w-20 text-right">{formatBytes(item.bytes)}</span>
      <div className="flex gap-1 opacity-0 group-hover:opacity-100 transition-opacity">
        <button title="Show in Finder" onClick={() => onReveal(item.path)}
                className="no-drag size-8 grid place-items-center rounded-lg text-muted hover:text-text hover:bg-white/10 cursor-default">
          <Icon name="eye" size={16}/>
        </button>
        <button
          title="Move to Trash"
          onClick={() => (confirming ? onTrash(item.path) : setConfirming(true))}
          className={`no-drag h-8 grid place-items-center rounded-lg cursor-default transition-all
            ${confirming ? 'px-2.5 bg-pink/20 text-pink text-xs font-medium' : 'w-8 text-muted hover:text-pink hover:bg-pink/10'}`}
        >
          {confirming ? 'Move to Trash?' : <Icon name="trash" size={16}/>}
        </button>
      </div>
    </div>
  )
}

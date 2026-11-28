import type {CategoryUsage} from '../../../shared/lib/types'
import {formatBytes, formatPercent} from '../../../shared/lib/format'
import {useI18n} from '../../../i18n/providers/I18nProvider'
import {Bar} from '../../../shared/components/atoms/Bar'
import {categoryIcon} from '../../../shared/components/atoms/Icon'
import {IconChip} from '../../../shared/components/atoms/IconChip'

interface CategoryRowProps {
  category: CategoryUsage
  total: number
  selected: boolean
  onSelect: () => void
}

export function CategoryRow({category, total, selected, onSelect}: CategoryRowProps) {
  const {t, locale, categoryName} = useI18n()
  const share = total > 0 ? category.bytes / total : 0
  return (
    <button
      onClick={onSelect}
      className={`no-drag w-full text-left flex items-center gap-3 px-3 py-2.5 rounded-2xl transition-colors cursor-default
        ${selected ? 'bg-white/[0.07] ring-1 ring-white/10' : 'hover:bg-white/[0.04]'}`}
    >
      <IconChip icon={categoryIcon(category.id)} color={category.color} size="sm"/>
      <div className="flex-1 min-w-0">
        <div className="flex items-center gap-2">
          <span className="truncate text-sm shrink-0 max-w-[65%]">{categoryName(category)}</span>
          {category.reclaimable && category.bytes > 0 && (
            <span className="text-[10px] uppercase tracking-wider text-purple bg-purple/10 px-1.5 py-0.5 rounded-md min-w-0 truncate">
              {t('results.reclaimable')}
            </span>
          )}
          <span className="flex-1"/>
          <span className="text-sm tabular-nums whitespace-nowrap shrink-0">{formatBytes(category.bytes, locale)}</span>
        </div>
        <div className="mt-1.5 flex items-center gap-2">
          <div className="flex-1"><Bar percent={share * 100} color={category.color} height={4}/></div>
          <span className="text-[11px] text-muted tabular-nums w-10 text-right">{formatPercent(share, locale)}</span>
        </div>
      </div>
    </button>
  )
}

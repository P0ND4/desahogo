import type {CategoryUsage} from '../../../shared/lib/types'
import {useI18n} from '../../../i18n/providers/I18nProvider'
import {CategoryRow} from './CategoryRow'

interface CategoryListProps {
  categories: CategoryUsage[]
  scannedBytes: number
  selectedId: string | null
  onSelect: (id: string) => void
}

export function CategoryList({categories, scannedBytes, selectedId, onSelect}: CategoryListProps) {
  const {t} = useI18n()
  const visible = categories.filter(c => c.bytes > 0)
  return (
    <aside className="min-h-0 flex flex-col rounded-3xl bg-surface/80 ring-1 ring-white/5 overflow-hidden">
      <h2 className="px-5 pt-5 pb-3 text-xs uppercase tracking-wider text-muted">{t('results.categoriesTitle')}</h2>
      <div className="flex-1 overflow-y-auto scrollbar-thin px-2 pb-3 space-y-0.5">
        {visible.map(c => (
          <CategoryRow key={c.id} category={c} total={scannedBytes} selected={c.id === selectedId}
                       onSelect={() => onSelect(c.id)}/>
        ))}
      </div>
    </aside>
  )
}

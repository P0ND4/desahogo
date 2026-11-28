import {useCallback} from 'react'
import {backend, errorMessage} from '../../../shared/lib/backend'
import {canTrash, hasClones, selectedPaths, selectionTotals} from '../lib/duplicates'
import {formatBytes, formatCount} from '../../../shared/lib/format'
import {useI18n} from '../../../i18n/providers/I18nProvider'
import {useSharedDuplicates} from '../../../app/providers/DuplicatesContext'
import {DuplicatesIntro} from '../components/DuplicatesIntro'
import {DuplicatesProgressView} from '../components/DuplicatesProgressView'
import {DuplicatesSummary} from '../components/DuplicatesSummary'
import {DuplicateGroupCard} from '../components/DuplicateGroupCard'
import {DuplicatesConfirmDialog} from '../components/DuplicatesConfirmDialog'
import {Button} from '../../../shared/components/atoms/Button'
import {Icon} from '../../../shared/components/atoms/Icon'
import type {ToastMessage} from '../../../shared/components/organisms/Toast'

interface DuplicatesContainerProps {
  home: string
  notify: (kind: ToastMessage['kind'], text: string) => void
  describeError: (raw: string | null) => string | null
  /** Called after copies move to the Trash (e.g. to refresh disk usage). */
  onChanged: () => void
}

/** Duplicates section: intro, live progress, groups of identical files and moving copies to the Trash. */
export function DuplicatesContainer({home, notify, describeError, onChanged}: DuplicatesContainerProps) {
  const {t, locale} = useI18n()
  const d = useSharedDuplicates()

  const reveal = useCallback((path: string) => void backend.revealInFinder(path).catch(() => {}), [])

  const run = useCallback(async () => {
    try {
      const res = await d.trash()
      onChanged()
      const size = formatBytes(res.movedBytes, locale)
      if (res.failures.length > 0) {
        notify('error', t('duplicates.partialToast', {
          count: formatCount(res.movedItems, locale), failed: formatCount(res.failures.length, locale),
        }))
      } else notify('success', t('duplicates.movedToast', {size}))
    } catch (e) {
      notify('error', describeError(errorMessage(e)) ?? t('errors.generic'))
    }
  }, [d, onChanged, notify, describeError, t, locale])

  if (d.status === 'scanning') {
    return <DuplicatesProgressView progress={d.progress} startedAt={d.startedAt} home={home} onCancel={d.cancel}/>
  }
  if (!d.report || d.status === 'error') {
    return <DuplicatesIntro error={d.status === 'error' ? (describeError(d.error) ?? t('errors.generic')) : null}
                            onStart={() => void d.start()}/>
  }

  const report = d.report
  const totals = selectionTotals(report, d.selected)
  const clones = hasClones(report)

  if (report.groups.length === 0) {
    return (
      <div className="flex-1 flex flex-col items-center justify-center gap-4 px-8 pb-16 text-center">
        <span className="size-16 rounded-3xl bg-[#34A853]/12 text-[#34A853] grid place-items-center">
          <Icon name="check" size={30} strokeWidth={2.4}/>
        </span>
        <h1 className="text-2xl font-semibold tracking-tight">{t('duplicates.empty')}</h1>
        <p className="text-sm text-muted max-w-sm">{t('duplicates.emptyBody')}</p>
        <Button variant="secondary" size="sm" icon="refresh" onClick={() => void d.start()}>{t('duplicates.rescan')}</Button>
      </div>
    )
  }

  return (
    <div className="flex-1 min-h-0 overflow-y-auto scrollbar-thin pl-1 pr-6 pb-6 pt-1">
      <DuplicatesSummary report={report} totals={totals} canTrash={canTrash(report, d.selected)} trashing={d.trashing}
                         clones={clones} onKeepOldest={d.selectOldest} onKeepNewest={d.selectNewest}
                         onRescan={() => void d.start()} onTrash={d.confirm}/>
      <div className="mt-4 flex flex-col gap-3">
        {report.groups.map(g => (
          <DuplicateGroupCard key={g.id} group={g} home={home} expanded={d.expanded.has(g.id)} selected={d.selected}
                              busy={d.trashing} onToggleExpanded={() => d.toggleExpanded(g.id)}
                              onToggle={path => d.toggle(g, path)} onReveal={reveal}/>
        ))}
      </div>
      {d.confirming && canTrash(report, d.selected) && (
        <DuplicatesConfirmDialog paths={selectedPaths(report, d.selected)} totals={totals} home={home} clones={clones}
                                 onCancel={d.cancelConfirm} onConfirm={() => void run()}/>
      )}
    </div>
  )
}

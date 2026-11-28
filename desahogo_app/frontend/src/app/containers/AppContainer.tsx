import {useCallback, useEffect, useState, type ReactNode} from 'react'
import {backend, demoScene, initialSection} from '../../shared/lib/backend'
import type {SectionId} from '../../shared/lib/navigation'
import {useI18n} from '../../i18n/providers/I18nProvider'
import {useOverview} from '../../features/overview/hooks/useOverview'
import {useSharedScan} from '../providers/ScanContext'
import {useQuickClean} from '../../features/overview/hooks/useQuickClean'
import {useSectionShortcuts} from '../hooks/useSectionShortcuts'
import {AppShell} from '../../shared/components/templates/AppShell'
import {TopBar} from '../../shared/components/organisms/TopBar'
import {Sidebar, type SidebarItem} from '../../shared/components/organisms/Sidebar'
import {SectionPlaceholder} from '../../shared/components/organisms/SectionPlaceholder'
import {QuickCleanDialog} from '../../features/overview/components/QuickCleanDialog'
import {Toast, type ToastMessage} from '../../shared/components/organisms/Toast'
import {PermissionBanner} from '../../shared/components/molecules/PermissionBanner'
import {Button} from '../../shared/components/atoms/Button'
import {OverviewContainer} from '../../features/overview/containers/OverviewContainer'
import {RecommendationsContainer} from '../../features/recommendations/containers/RecommendationsContainer'
import {DuplicatesContainer} from '../../features/duplicates/containers/DuplicatesContainer'
import {UninstallerContainer} from '../../features/uninstaller/containers/UninstallerContainer'
import {SpaceMapContainer} from '../../features/space-map/containers/SpaceMapContainer'
import {HistoryContainer} from '../../features/history/containers/HistoryContainer'
import {SettingsContainer} from '../../features/settings/containers/SettingsContainer'

const SIDEBAR_ITEMS: readonly SidebarItem[] = [
  {id: 'overview', icon: 'home'},
  {id: 'recommendations', icon: 'lightbulb'},
  {id: 'spaceMap', icon: 'treemap'},
  {id: 'history', icon: 'history'},
  {id: 'duplicates', icon: 'copy'},
  {id: 'uninstaller', icon: 'package'},
  {id: 'settings', icon: 'settings'},
]

/** App frame: top bar, sidebar navigation, shared dialogs and the active section. */
export function AppContainer() {
  const {t} = useI18n()
  const {overview, refresh} = useOverview()
  const scan = useSharedScan()
  const clean = useQuickClean(refresh)
  const [section, setSection] = useState<SectionId>(initialSection)
  const [toast, setToast] = useState<ToastMessage | null>(null)

  useSectionShortcuts(setSection)

  // Menu bar item actions: the backend already brought the window to the front.
  const {show: showQuickClean} = clean
  const {start: startScan, status: scanStatus} = scan
  useEffect(() => backend.onTrayQuickClean(() => void showQuickClean()), [showQuickClean])
  useEffect(() => backend.onTrayScan(() => {
    setSection('overview')
    if (scanStatus !== 'scanning') void startScan()
  }), [startScan, scanStatus])

  useEffect(() => {
    if (demoScene === 'clean') void clean.show()
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  /** Maps backend errors to translated messages. */
  const describeError = useCallback((raw: string | null) => {
    if (!raw) return null
    if (/protected/i.test(raw)) return t('errors.protected')
    if (/at least one copy/i.test(raw)) return t('errors.lastCopy')
    if (/already running/i.test(raw)) return t('errors.scanRunning')
    if (/app is running/i.test(raw)) return t('errors.appRunning')
    if (/busy with another cleanup/i.test(raw)) return t('errors.otherCleanup')
    if (/run a scan first/i.test(raw)) return t('placeholder.spaceMapNeedsScan')
    if (/not in the space map/i.test(raw)) return t('errors.notInMap')
    if (/two scans are needed/i.test(raw)) return t('history.empty')
    return raw
  }, [t])

  const notify = useCallback((kind: ToastMessage['kind'], text: string) => {
    const id = Date.now()
    setToast({id, kind, text})
    setTimeout(() => setToast(current => (current?.id === id ? null : current)), 3200)
  }, [])

  const icon = SIDEBAR_ITEMS.find(i => i.id === section)!.icon
  const placeholder = (description: string, extra?: {notice?: string, action?: ReactNode, comingSoon?: boolean}) => (
    <SectionPlaceholder icon={icon} title={t(`nav.${section}`)} description={description} {...extra}/>
  )

  const content = (() => {
    switch (section) {
      case 'overview':
        return <OverviewContainer overview={overview} refreshOverview={refresh} onQuickClean={clean.show}
                                  notify={notify} describeError={describeError}/>
      case 'recommendations':
        return <RecommendationsContainer home={overview?.home ?? ''} notify={notify} describeError={describeError}
                                         onChanged={() => void refresh()}/>
      case 'duplicates':
        return <DuplicatesContainer home={overview?.home ?? ''} notify={notify} describeError={describeError}
                                    onChanged={() => void refresh()}/>
      case 'uninstaller':
        return <UninstallerContainer home={overview?.home ?? ''} notify={notify} describeError={describeError}
                                     onChanged={() => void refresh()}/>
      case 'spaceMap':
        if (scan.result) {
          return <SpaceMapContainer home={overview?.home ?? ''} notify={notify} describeError={describeError}
                                    onChanged={() => void refresh()}/>
        }
        return placeholder(t('placeholder.spaceMap'), {
          comingSoon: false,
          notice: t('placeholder.spaceMapNeedsScan'),
          action: <Button variant="ghost" size="sm" icon="home" onClick={() => setSection('overview')}>
            {t('placeholder.goToOverview')}
          </Button>,
        })
      case 'history':
        return <HistoryContainer overview={overview} notify={notify} describeError={describeError}
                                 onGoToOverview={() => setSection('overview')}/>
      case 'settings':
        return <SettingsContainer overview={overview} notify={notify}/>
    }
  })()

  return (
    <AppShell
      header={
        <TopBar canRescan={section === 'overview' && scan.status === 'done'} scanning={scan.status === 'scanning'}
                onRescan={scan.start} onQuickClean={clean.show} onZoom={backend.toggleMaximise}/>
      }
      sidebar={<Sidebar items={SIDEBAR_ITEMS} active={section} onSelect={setSection}/>}
      banner={overview && !overview.hasFullDiskAccess &&
        <PermissionBanner onOpenSettings={() => void backend.openFullDiskAccessSettings()}/>}
      overlay={
        <>
          {clean.open && (
            <QuickCleanDialog phase={clean.phase} preview={clean.preview} selected={clean.selected}
                              result={clean.result} home={overview?.home ?? ''} error={describeError(clean.error)}
                              onToggle={clean.toggle} onRun={clean.run} onEmptyTrash={clean.emptyTrash}
                              onClose={clean.close}/>
          )}
          <Toast toast={toast}/>
        </>
      }
    >
      {content}
    </AppShell>
  )
}

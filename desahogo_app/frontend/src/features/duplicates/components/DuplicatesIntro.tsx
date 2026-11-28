import {useI18n} from '../../../i18n/providers/I18nProvider'
import {Button} from '../../../shared/components/atoms/Button'
import {Icon, type IconName} from '../../../shared/components/atoms/Icon'

interface DuplicatesIntroProps {
  error: string | null
  onStart: () => void
}

const STEPS: {icon: IconName, title: string, hint: string}[] = [
  {icon: 'file', title: 'duplicates.stepSize', hint: 'duplicates.stepSizeHint'},
  {icon: 'search', title: 'duplicates.stepHash', hint: 'duplicates.stepHashHint'},
  {icon: 'shield', title: 'duplicates.stepReview', hint: 'duplicates.stepReviewHint'},
]

/** Explains how the duplicate finder works before the first scan. */
export function DuplicatesIntro({error, onStart}: DuplicatesIntroProps) {
  const {t} = useI18n()
  return (
    <div className="flex-1 flex flex-col items-center justify-center gap-7 px-8 pb-12 text-center">
      <div className="relative">
        <div className="absolute inset-0 -m-6 rounded-full bg-[radial-gradient(closest-side,rgba(155,114,203,0.22),transparent)]"/>
        <span className="relative size-20 rounded-3xl gradient-border grid place-items-center glow">
          <Icon name="copy" size={34} className="text-purple"/>
        </span>
      </div>
      <div className="max-w-lg">
        <h1 className="text-3xl font-semibold tracking-tight">
          {t('duplicates.introTitleStart')} <span className="gradient-text">{t('duplicates.introTitleAccent')}</span>
        </h1>
        <p className="text-muted mt-3 text-sm leading-relaxed">{t('duplicates.introBody')}</p>
      </div>
      <ol className="grid grid-cols-3 gap-3 w-full max-w-2xl">
        {STEPS.map((s, i) => (
          <li key={s.title} className="rounded-2xl bg-surface/80 ring-1 ring-white/5 px-4 py-4 text-left">
            <div className="flex items-center gap-2">
              <span className="size-7 rounded-lg bg-purple/15 text-purple grid place-items-center text-xs font-semibold">{i + 1}</span>
              <Icon name={s.icon} size={15} className="text-muted"/>
            </div>
            <div className="text-sm font-medium mt-3">{t(s.title)}</div>
            <p className="text-xs text-muted mt-1 leading-snug">{t(s.hint)}</p>
          </li>
        ))}
      </ol>
      <Button variant="primary" size="lg" icon="search" onClick={onStart}>{t('duplicates.start')}</Button>
      <p className="text-[11px] text-muted max-w-md -mt-2">{t('duplicates.excluded')}</p>
      {error && <p className="text-pink text-sm">{t('duplicates.error')} · {error}</p>}
    </div>
  )
}

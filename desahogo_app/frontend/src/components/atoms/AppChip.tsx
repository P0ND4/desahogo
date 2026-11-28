import {appColor, appMonogram} from '../../lib/uninstaller'

interface AppChipProps {
  name: string
  bundleId: string
  size?: 'md' | 'lg'
}

const sizes = {md: 'size-10 rounded-xl text-[13px]', lg: 'size-14 rounded-2xl text-lg'} as const

/** Monogram chip standing in for an app icon, tinted with a stable color per app. */
export function AppChip({name, bundleId, size = 'md'}: AppChipProps) {
  const color = appColor(bundleId)
  return (
    <span aria-hidden className={`${sizes[size]} grid place-items-center shrink-0 font-semibold tracking-tight`}
          style={{background: `color-mix(in srgb, ${color} 16%, transparent)`, color}}>
      {appMonogram(name)}
    </span>
  )
}

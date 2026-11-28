import {Icon, type IconName} from './Icon'

interface IconChipProps {
  icon: IconName
  color: string
  size?: 'sm' | 'md' | 'lg'
}

const sizes = {sm: ['size-8 rounded-xl', 15], md: ['size-10 rounded-xl', 18], lg: ['size-12 rounded-2xl', 22]} as const

/** Rounded square tinted with a category color. */
export function IconChip({icon, color, size = 'md'}: IconChipProps) {
  const [box, iconSize] = sizes[size]
  return (
    <span className={`${box} grid place-items-center shrink-0`}
          style={{background: `color-mix(in srgb, ${color} 16%, transparent)`, color}}>
      <Icon name={icon} size={iconSize}/>
    </span>
  )
}

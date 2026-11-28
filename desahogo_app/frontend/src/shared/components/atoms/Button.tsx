import type {ButtonHTMLAttributes, ReactNode} from 'react'
import {Icon, type IconName} from './Icon'

type Variant = 'primary' | 'secondary' | 'ghost' | 'danger'
type Size = 'sm' | 'md' | 'lg'

interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: Variant
  size?: Size
  icon?: IconName
  children?: ReactNode
}

const variants: Record<Variant, string> = {
  primary: 'gradient-bg text-white glow hover:brightness-110',
  secondary: 'bg-surface-2 text-text hover:bg-[#333537] border border-line',
  ghost: 'text-muted hover:text-text hover:bg-surface-2',
  danger: 'bg-pink/15 text-pink hover:bg-pink/25 border border-pink/30',
}

const sizes: Record<Size, string> = {
  sm: 'h-8 px-3 text-xs gap-1.5 rounded-full',
  md: 'h-10 px-4 text-sm gap-2 rounded-full',
  lg: 'h-14 px-8 text-base gap-2.5 rounded-full font-semibold',
}

export function Button({variant = 'secondary', size = 'md', icon, children, className = '', ...rest}: ButtonProps) {
  return (
    <button
      className={`no-drag inline-flex items-center justify-center whitespace-nowrap font-medium transition-all duration-150
        active:scale-[0.97] disabled:opacity-40 disabled:pointer-events-none cursor-default
        ${variants[variant]} ${sizes[size]} ${className}`}
      {...rest}
    >
      {icon && <Icon name={icon} className="shrink-0" size={size === 'lg' ? 20 : size === 'sm' ? 14 : 16}/>}
      {children}
    </button>
  )
}

import type {ReactNode} from 'react'

interface AppShellProps {
  header: ReactNode
  sidebar: ReactNode
  banner?: ReactNode
  children: ReactNode
  overlay?: ReactNode
}

export function AppShell({header, sidebar, banner, children, overlay}: AppShellProps) {
  return (
    <div className="h-full flex flex-col relative">
      <div className="pointer-events-none absolute -top-40 left-1/2 -translate-x-1/2 h-80 w-[720px] rounded-full
                      bg-[radial-gradient(closest-side,rgba(66,133,244,0.16),rgba(155,114,203,0.08),transparent)]"/>
      {header}
      <div className="flex-1 min-h-0 flex relative">
        {sidebar}
        <div className="flex-1 min-w-0 min-h-0 flex flex-col">
          {banner}
          <main className="flex-1 min-h-0 flex flex-col relative">{children}</main>
        </div>
      </div>
      {overlay}
    </div>
  )
}

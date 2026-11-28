import {Icon} from '../atoms/Icon'

export interface ToastMessage {
  id: number
  kind: 'success' | 'error'
  text: string
}

export function Toast({toast}: { toast: ToastMessage | null }) {
  if (!toast) return null
  const ok = toast.kind === 'success'
  return (
    <div key={toast.id}
         className="fixed bottom-6 left-1/2 -translate-x-1/2 z-50 flex items-center gap-2.5 rounded-full
                    bg-surface-2 ring-1 ring-white/10 shadow-2xl px-4 py-2.5 text-sm">
      <span className={ok ? 'text-[#34A853]' : 'text-pink'}><Icon name={ok ? 'check' : 'alert'} size={16}/></span>
      {toast.text}
    </div>
  )
}

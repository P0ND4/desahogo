import {useEffect, useRef, useState} from 'react'

/** Size of an element in CSS pixels, kept up to date with a ResizeObserver. */
export function useElementSize<T extends HTMLElement>() {
  const ref = useRef<T>(null)
  const [size, setSize] = useState({width: 0, height: 0})
  useEffect(() => {
    const el = ref.current
    if (!el) return
    const update = () => {
      const r = el.getBoundingClientRect()
      setSize(prev => (prev.width === r.width && prev.height === r.height ? prev : {width: r.width, height: r.height}))
    }
    update()
    const ro = new ResizeObserver(update)
    ro.observe(el)
    window.addEventListener('resize', update)
    return () => {
      ro.disconnect()
      window.removeEventListener('resize', update)
    }
  }, [])
  return {ref, ...size}
}

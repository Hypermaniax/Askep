import { useEffect, useRef, useState } from 'react'

import heroAsramaFallback from '@/assets/hero-asrama.svg'
import { cn } from '@/lib/utils'

import { createHeroAsramaScene } from './hero-asrama-scene'

function canUseWebGL() {
  return (
    typeof window !== 'undefined' &&
    ('WebGLRenderingContext' in window || 'WebGL2RenderingContext' in window)
  )
}

export function HeroAsramaScene() {
  const containerRef = useRef<HTMLDivElement>(null)
  const canvasRef = useRef<HTMLCanvasElement>(null)
  const [failed, setFailed] = useState(() => !canUseWebGL())
  const [ready, setReady] = useState(false)

  useEffect(() => {
    if (failed) return
    let disposed = false
    let cleanup: (() => void) | undefined

    void import('three')
      .then((THREE) => {
        if (disposed) return
        const canvas = canvasRef.current
        const container = containerRef.current
        if (!canvas || !container) {
          setFailed(true)
          return
        }
        const dispose = createHeroAsramaScene(THREE, canvas, container)
        if (!dispose) {
          setFailed(true)
          return
        }
        cleanup = dispose
        setReady(true)
      })
      .catch(() => {
        if (!disposed) setFailed(true)
      })

    return () => {
      disposed = true
      cleanup?.()
    }
  }, [failed])

  return (
    <div ref={containerRef} className="relative h-full w-full touch-pan-y">
      {failed ? (
        <img
          src={heroAsramaFallback}
          alt="Ilustrasi 3D gedung Asrama Kepulauan Riau"
          className="h-full w-full object-contain"
        />
      ) : (
        <>
          <img
            src={heroAsramaFallback}
            alt=""
            aria-hidden="true"
            className={cn(
              'absolute inset-0 h-full w-full object-contain transition-opacity duration-200 motion-reduce:transition-none',
              ready ? 'opacity-0' : 'opacity-100',
            )}
          />
          <canvas
            ref={canvasRef}
            role="img"
            aria-label="Ilustrasi 3D gedung Asrama Kepulauan Riau"
            className={cn(
              'relative h-full w-full transition-opacity duration-300 motion-reduce:transition-none',
              ready ? 'opacity-100' : 'opacity-0',
            )}
          />
        </>
      )}
    </div>
  )
}

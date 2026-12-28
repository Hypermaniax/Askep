import * as React from 'react'
import { cn } from '@/lib/utils'

const headingSizes = {
  sm: 'text-lg',
  md: 'text-2xl',
  lg: 'text-3xl sm:text-4xl',
  xl: 'text-4xl sm:text-5xl lg:text-6xl',
} as const

type PixelHeadingProps = React.HTMLAttributes<HTMLHeadingElement> & {
  as?: 'h1' | 'h2' | 'h3' | 'p'
  size?: keyof typeof headingSizes
}

function PixelHeading({
  as: Component = 'h2',
  size = 'md',
  className,
  ...props
}: PixelHeadingProps) {
  return (
    <Component
      className={cn(
        'font-display leading-tight tracking-wide text-foreground uppercase',
        headingSizes[size],
        className,
      )}
      {...props}
    />
  )
}

export { PixelHeading }

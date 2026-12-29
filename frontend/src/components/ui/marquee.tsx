type MarqueeProps = {
  items: string[]
  label?: string
}

const COPIES = 8

function MarqueeSequence({
  items,
  clone,
  prefix,
}: {
  items: string[]
  clone: boolean
  prefix: string
}) {
  return (
    <span
      data-clone={clone ? 'true' : undefined}
      className="marquee-sequence inline-flex shrink-0 items-center"
    >
      {items.map((item, index) => (
        <span
          key={`${prefix}-${item}-${index}`}
          className="mx-2 inline-flex items-center gap-3 sm:mx-3.5"
        >
          <span
            className={
              index % 2 === 0
                ? `rounded-base border-2 border-border px-3 py-1.5 shadow-hard-sm ${
                    index % 4 === 2
                      ? 'bg-destructive text-destructive-foreground'
                      : 'bg-primary text-primary-foreground'
                  }`
                : 'px-2 py-1.5 text-foreground'
            }
          >
            {item}
          </span>
          <span
            aria-hidden="true"
            className={index % 2 === 0 ? 'text-primary' : 'text-destructive'}
          >
            ✦
          </span>
        </span>
      ))}
    </span>
  )
}

export default function Marquee({ items, label = 'Kategori konten' }: MarqueeProps) {
  const copies = Array.from({ length: COPIES }, (_, index) => index)

  return (
    <section
      aria-label={label}
      className="relative flex w-full items-center overflow-hidden border-y-[3px] border-border bg-secondary"
    >
      <div className="relative flex w-full overflow-hidden" aria-hidden="true">
        <div
          data-testid="marquee-track"
          className="marquee-track flex shrink-0 items-center whitespace-nowrap py-3 font-display text-base tracking-wide text-foreground sm:text-lg"
        >
          {copies.map((copyIndex) => (
            <MarqueeSequence
              key={`primary-${copyIndex}`}
              items={items}
              clone={copyIndex > 0}
              prefix={`primary-${copyIndex}`}
            />
          ))}
        </div>
        <div
          aria-hidden="true"
          data-testid="marquee-track-second"
          className="marquee-track-second absolute top-0 left-0 flex shrink-0 items-center whitespace-nowrap py-3 font-display text-base tracking-wide text-foreground sm:text-lg"
        >
          {copies.map((copyIndex) => (
            <MarqueeSequence
              key={`secondary-${copyIndex}`}
              items={items}
              clone
              prefix={`secondary-${copyIndex}`}
            />
          ))}
        </div>
      </div>
      <ul className="sr-only">
        {items.map((item) => (
          <li key={item}>{item}</li>
        ))}
      </ul>
    </section>
  )
}

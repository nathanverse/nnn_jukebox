function Icon({ d }: { d: string }) {
  return (
    <svg width="14" height="14" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
      <path d={d} />
    </svg>
  )
}

export const PlayIcon = () => <Icon d="M7 4.5v15l13-7.5z" />
export const PauseIcon = () => <Icon d="M6 4.5h4.5v15H6zM13.5 4.5H18v15h-4.5z" />
export const SkipIcon = () => <Icon d="M5 5v14l10-7zM16.5 5h3v14h-3z" />

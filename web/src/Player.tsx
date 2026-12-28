import { useEffect, useState } from 'react'
import { play, positionNow, skip, usePlayer } from './playback'
import { PauseIcon, PlayIcon, SkipIcon } from './icons'

const clock = (ms: number) => {
  const seconds = Math.floor(ms / 1000)
  return `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, '0')}`
}

function Progress() {
  const state = usePlayer()
  const [, redraw] = useState(0)
  useEffect(() => {
    const timer = setInterval(() => redraw((n) => n + 1), 500)
    return () => clearInterval(timer)
  }, [])
  const position = positionNow(state)
  return (
    <div className="bar">
      <span>{clock(position)}</span>
      <progress aria-label="Progress" max={state.durationMs || 1} value={state.durationMs ? position : 0} />
      <span>{state.durationMs ? clock(state.durationMs) : '–:––'}</span>
    </div>
  )
}

/** The player at the bottom left. `empty`: the current week has no songs. */
function Player({ empty }: { empty: boolean }) {
  const { playback, active, song, paused, busy, blocked, error } = usePlayer()
  const notice = (lead: string, text: string) => (
    <>
      <p className="lead">{lead}</p>
      <p>{text}</p>
    </>
  )

  let content
  if (active && song) {
    content = (
      <>
        <div className="now-top">
          {song.imageUrl ? <img src={song.imageUrl} alt="" width={88} height={88} /> : <span className="cover" />}
          <div>
            <h2>{song.title}</h2>
            <p>{song.artists}</p>
            <p className="by">
              {paused ? 'Paused' : 'Now playing'} · Picked by <b>{song.pickedBy}</b>
            </p>
          </div>
        </div>
        <Progress />
        <div className="controls">
          <button className="pill primary" disabled={busy} onClick={() => play()}>
            {paused ? <PlayIcon /> : <PauseIcon />}
            {paused ? 'Play' : 'Pause'}
          </button>
          <button className="pill ghost" disabled={busy} onClick={skip}>
            <SkipIcon />
            Skip
          </button>
          <a href={song.url} target="_blank" rel="noreferrer">
            Open in Spotify
          </a>
        </div>
      </>
    )
  } else if (blocked === 'browser') {
    content = notice('This browser cannot play music.', 'Use Chrome, Firefox or Edge on a computer.')
  } else if (blocked === 'spotify') {
    content = notice('Spotify is not connected.', 'Ask the host to connect it.')
  } else if (playback && playback.status !== 'idle' && !playback.mine) {
    const doing = playback.status === 'paused' ? 'Paused' : 'Playing'
    content = notice(
      `🎧 ${playback.listener} has the aux`,
      `${playback.song ? `${doing} ${playback.song.title}. ` : ''}You can play when ${playback.listener} stops.`,
    )
  } else if (empty) {
    content = notice('No songs yet.', 'Search on the right to add the first one.')
  } else {
    content = (
      <>
        {notice('Nobody’s on the aux. Hit play and it’s yours.', 'Or choose any song from the list.')}
        <div className="controls">
          <button className="pill primary" disabled={busy} onClick={() => play()}>
            <PlayIcon />
            {busy ? 'Starting…' : 'Play'}
          </button>
        </div>
      </>
    )
  }
  return (
    <div className="now">
      {content}
      {error && <p role="alert">{error}</p>}
    </div>
  )
}

export default Player

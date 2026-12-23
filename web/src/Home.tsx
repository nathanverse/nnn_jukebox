import type { Member } from './api'
import Invite from './Invite'
import Search from './Search'
import SpotifyLink from './SpotifyLink'

function Home({ member, onLogOut }: { member: Member; onLogOut: () => void }) {
  return (
    <main className="card">
      <h1>Hi, {member.displayName}</h1>
      <p>The jukebox is not playing yet. It is next to be built.</p>
      <Search />
      {member.role === 'host' && <SpotifyLink />}
      {member.role === 'host' && <Invite />}
      <button className="pill ghost" onClick={onLogOut}>
        Log out
      </button>
    </main>
  )
}

export default Home

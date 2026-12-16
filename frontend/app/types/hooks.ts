import type { TorrentShowDTO } from '~~/bindings/lightorrent/internal/torrent/models'

declare module '#app' {
    interface RuntimeNuxtHooks {
        'about:show': () => void
        'torrent:add': () => void
        'torrent:preview': (source:string) => void
        'torrent:details': (hash:string) => void
        'torrent:delete': (t:TorrentShowDTO) => void
    }
}

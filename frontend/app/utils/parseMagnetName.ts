export function parseMagnetName(magnetUrl: string): string | null {
    try {
        const url = new URL(magnetUrl.trim())
        if (url.protocol !== 'magnet:') return null
        const dn = url.searchParams.get('dn')
        return dn ? decodeURIComponent(dn.replace(/\+/g, ' ')) : null
    } catch {
        return null
    }
}

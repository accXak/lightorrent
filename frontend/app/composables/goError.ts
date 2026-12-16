export default function goError(err: string, details?: any): string {
    const { $i18n } = useNuxtApp()
    const key = `err.${err}`

    return $i18n.te(key) ? $i18n.t(key, details ?? {}) : err
}
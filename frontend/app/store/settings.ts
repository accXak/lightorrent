import type { AppSettings } from '~~/bindings/lightorrent/internal/settings/models'
import { Get, Update } from '~~/bindings/lightorrent/internal/settings/settingsservice'
import { SpeedLimits } from '~~/bindings/lightorrent/internal/torrent/torrentservice'

export const useSettingsStore = defineStore('settings', () => {
    const param = reactive<AppSettings>({
        defaultDir: '',
        lastDir: '',
        dirs: [],

        limits: { up: 0, down: 0 },

        locale: '',
        frame: true,
        theme: 'dark',
        color: '',
    })
    watch(() => param, v => save(), { deep: true })
    watch(() => param.limits, v => SpeedLimits(v.up, v.down), { deep: true })

    async function load () {
        try {
            const r = await Get()
            if (!r.dirs) r.dirs = []
            Object.assign(param, r)
        } catch (e) {}
    }
    async function save () { const r = Update(param) }

    const dir = {
        add: (path:string) => {
            if (!param.dirs?.includes(path)) param.dirs!.push(path)
            if (param.lastDir != path) param.lastDir = path
        },
        remove: (path:string) => {
            const index = param.dirs!.findIndex(d => d == path)
            if (index != -1) param.dirs!.splice(index, 1)
        }
    }

    load()

    return { param, dir }
})
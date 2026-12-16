export function onBeforeLeave (el: Element) {
    const htmlEl = el as HTMLElement

    const { width, height } = htmlEl.getBoundingClientRect()
    const top = htmlEl.offsetTop
    const left = htmlEl.offsetLeft

    htmlEl.style.width = `${width}px`
    htmlEl.style.height = `${height}px`
    htmlEl.style.top = `${top}px`
    htmlEl.style.left = `${left}px`

    htmlEl.style.position = 'absolute'
}
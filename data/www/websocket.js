onLoad.push(() => {
    ws = new WebSocket(config.wsURL)
    ws.onerror = (ev) => {
        console.log(ev)
    }
    ws.onclose = (cev) => {
        console.log(cev)
    }
    ws.onopen = (ev) => {
        console.log(ev)
    }
    ws.onmessage = (ev) => {
        console.log(ev.data)
        const idx = ev.data.indexOf("|")
        const pre = ev.data.substr(0, idx)
        const payload = ev.data.substr(idx+1)
        if (pre.length == 0 || payload.length == 0) {
            console.log("empty message")
            return
        }
        const msg = JSON.parse(payload)
        const handler = messageHandlers[pre]
        if (handler) {
            handler(msg)
        }
    }
})

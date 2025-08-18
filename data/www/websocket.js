function websocketInit() {
    const ws = new WebSocket(config.wsURL)
    ws.onerror = (ev) => {
        messageBox("WebSocket Error", ev)
    }
    ws.onclose = (cev) => {
        messageBox("WebSocket Closed", "The connection to the server has closed.")
    }
    ws.onopen = (ev) => {
    }
    ws.onmessage = (ev) => {
        console.log("message received:", ev.data)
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
    send = (tag, data) => {
        console.log(tag, data)
        if (ws.readyState != WebSocket.OPEN) {
            return
        }
        var msg = tag+"|"+JSON.stringify(data)
        ws.send(msg)
        console.log("message sent:", msg)
    }
}

// send(tag, data) sends the given data to the server with the tag.
var send;

onLoad.push(() => {
    messageHandlers["gChat"] = (msg) => {
        const e = document.createElement("p")
        e.innerText = msg.message
        const cl = document.querySelector("#chat-log")
        cl.append(e)
        e.scrollIntoView()
    }
    var e = document.querySelector("#chat-bar")
    e.addEventListener("keypress", (ev) => {
        if (ev.keyCode != 13) {
            return
        }
        var msg = e.value
        e.value = ""
        if (msg.length == 0) {
            return
        }
        if (ws.readyState != WebSocket.OPEN) {
            return
        }
        ws.send("gChat|"+JSON.stringify({
            "message": msg
        }))
    })
})

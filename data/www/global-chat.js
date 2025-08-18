onLoad.push(() => {
    messageHandlers["gChat"] = (msg) => {
        var t = "global"
        if (msg.speaker == "<SYSTEM>") {
            t = "system"
        }
        const ts = Date.parse(msg.timestamp)
        const dt = new Date(ts)
        var MM = dt.getMonth()+1
        var dd = dt.getDate()
        var hh = dt.getHours()
        var mm = dt.getMinutes()
        MM = ("0"+MM).substring(-2)
        dd = ("0"+dd).substring(-2)
        hh = ("0"+hh).substring(-2)
        mm = ("0"+mm).substring(-2)
        const dtStr = dd+"/"+MM+" "+hh+":"+mm
        const mSpan = document.createElement("span")
        mSpan.classList.add(t)
        mSpan.innerText = msg.message
        const dte = document.createElement("span")
        dte.classList.add(t, "date-stamp")
        dte.innerText = dtStr
        const ste = document.createElement("span")
        ste.classList.add(t, "speaker")
        ste.innerText = msg.speaker
        const p = document.createElement("p")
        p.append(dte, ste, mSpan)
        const cl = document.querySelector("#chat-log")
        cl.append(p)
        p.scrollIntoView()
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
        send("gChat", {
            "message": msg
        })
    })
})

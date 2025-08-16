// Configuration values.
const config = {
    "wsURL": "ws://localhost:8080/ws"
}

// ws is the global websocket instance.
var ws

// onLoad is an array of functions to call during window.onload.
var onLoad = []

// messageHandlers is the collection of all websocket message handlers.
var messageHandlers = {}

window.onload = function() {
    onLoad.forEach((fn) => {
        fn()
    })
}

// Configuration values.
const config = {
    "wsURL": "ws://localhost:8080/ws"
}

// onLoad is an array of functions to call during window.onload.
var onLoad = []

// messageHandlers is the collection of all websocket message handlers.
var messageHandlers = {}

// Program entry point.
window.addEventListener("load", () => {
    // Load all systems
    onLoad.forEach((fn) => {
        fn()
    })
    // Authentication check
    var ses = Cookies.get("session")
    if (ses === undefined) {
        loginModal()
    } else {
        websocketInit()
    }
})

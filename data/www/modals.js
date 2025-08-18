onLoad.push(() => {
    document.querySelectorAll(".close-button").forEach((e) => {
        e.addEventListener("click", () => {
            closeModals()
        })
    })
    // Register message handlers
    messageHandlers["showUI"] = () => {
        closeModals()
        document.querySelector("#body-wrapper").hidden = false
    }
    messageHandlers["setName"] = () => {
        closeModals()
        nameModal()
    }
    // Wire set character name modal
    document.querySelector("#name-modal").addEventListener("submit", (ev) => {
        ev.preventDefault() 
        send("setName", {
            "name": document.querySelector("#name-modal-name").value
        })
    })
})

// closeModals closes all modals.
function closeModals() {
    document.querySelector("#body-wrapper").hidden = true
    document.querySelector("#login-modal").hidden = true
    document.querySelector("#name-modal").hidden = true
    document.querySelector("#message-modal").hidden = true
}

// messageBox presents the message box modal.
function messageBox(title, msg) {
    document.querySelector("#message-modal").hidden = false
    document.querySelector("#message-modal-title").innerHTML = title
    document.querySelector("#message-modal-body").innerHTML = msg
}

// loginModal presents the login modal.
function loginModal() {
    document.querySelector("#login-modal").hidden = false
}

// nameModal presents the set character name modal.
function nameModal() {
    document.querySelector("#name-modal").hidden = false
}

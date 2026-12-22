function getDeviceType() {
    const userAgent = navigator.userAgent || "";

    if (/iPad|iPhone|iPod/.test(userAgent)) {
        return "ios";
    }

    if (/Android/.test(userAgent)) {
        return "android";
    }

    return "desktop";
}

document.addEventListener("DOMContentLoaded", function() {
    // Add the device-specific class to the body element
    const deviceType = getDeviceType();
    document.body.classList.add(deviceType);

    // Set device-specific instructions
    const instructions = document.getElementById("webapp-install-text");

    if (deviceType === "ios") {
        instructions.textContent = "To add this app to your home screen, tap the share icon and select 'Add to Home Screen'.";
    }

    if (deviceType === "android") {
        instructions.textContent = "To add this app to your home screen, tap your browser's menu icon and select 'Install The Site...'";
    }
});

package contract

// The single source for the app, Windows resources and update channel version.
// Change only when preparing a new public release.
var appVersion = "1.3.0"

const UpdateRepository = "sergioc0702/musica-nativa"

func Version() string { return appVersion }

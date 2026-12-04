//go:build darwin

package main

// botParentWatch is the poll interval of the bot's parent watch (d2denv.ParentWatchEnv); there is no Pdeathsig here.
const botParentWatch = "2s"

//go:build !darwin

package main

// botParentWatch is empty where the kernel (Pdeathsig) or the job object ends the bot with the launcher.
const botParentWatch = ""

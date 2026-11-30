package main

// Pid lets the memory watchdog find the engine below the bot.
func (p *execProc) Pid() int { return p.cmd.Process.Pid }

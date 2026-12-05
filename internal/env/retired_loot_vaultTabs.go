package env

// Graduated 2026-12-05 (card vaultgrad): the Ethereal Vault always works in tabs (positions, unit records, shelf for the old
// item-count records). The store itself still reads a log written without tabs (docs/vault.md, Tabs), and a measured run
// (D2BOT_RUN set) still keeps the vault out of its way.
func init() { retire("loot.vaultTabs") }

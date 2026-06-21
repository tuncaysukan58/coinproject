package storage

// Sinyal sonucu (outcome) durumlari.
const (
	OutcomePending = "pending" // henuz degerlendirilmedi
	OutcomeWin     = "win"     // satis hedefi tuttu
	OutcomeLoss    = "loss"    // stop tetiklendi
	OutcomeExpired = "expired" // pencere bitti, net sonuc yok
)

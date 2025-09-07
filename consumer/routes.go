package consumer

func (e *Engine) InitHandlers() {
	e.AddHandler("withdraws", "wallet_exchange", e.handlers.WithdrawHandler.Handle)
	e.AddHandler("credit_consume", "wallet_exchange", e.handlers.CreditHandler.Handle)
}

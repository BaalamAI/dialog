package state

// Phase flag keys stored in Session.Data.State.
const (
	KeyIsComplete         = "is_complete"
	KeyDiagnosticComplete = "diagnostic_complete"
	KeyCatalogComplete    = "catalog_complete"
	KeyRegisterComplete   = "register_complete"
	KeyQuoteComplete      = "quote_complete"
	KeyChosenPayment          = "chosen_payment"
	KeyTransfer               = "transfer"
	KeyPaymentLink            = "payment_link"
	KeyPreferredPaymentMethod = "preferred_payment_method"
	KeyLastProductsPurchased  = "last_products_purchased"
	KeyCropProgram            = "crop_program"
	KeyOrder                  = "order"
	KeyCurrency               = "currency"
	KeyCurrentProducts        = "current_products"
	KeyTotalAmount            = "total_amount"
)

func (st *State) IsDiagnosticComplete() bool {
	return st.Any2Bool(KeyDiagnosticComplete)
}

func (st *State) IsCatalogComplete() bool {
	return st.Any2Bool(KeyCatalogComplete)
}

func (st *State) IsQuoteComplete() bool {
	return st.Any2Bool(KeyQuoteComplete)
}

func (st *State) IsRegisterComplete() bool {
	return st.Any2Bool(KeyRegisterComplete)
}

func (st *State) IsPaymentChosen() bool {
	return st.Any2Bool(KeyChosenPayment) || st.Any2Bool(KeyTransfer) || st.Any2Bool(KeyPaymentLink)
}

func (st *State) IsFlowComplete() bool {
	return st.Any2Bool(KeyIsComplete)
}

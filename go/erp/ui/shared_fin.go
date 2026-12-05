package ui

import (
	common "github.com/saichler/l8erp/go/erp/common"
	"github.com/saichler/l8erp/go/types/fin"
	"github.com/saichler/l8types/go/ifs"
)

func registerFinTypes(resources ifs.IResources) {
	// General Ledger
	common.RegisterType(resources, &fin.Account{}, &fin.AccountList{}, "")
	common.RegisterType(resources, &fin.JournalEntry{}, &fin.JournalEntryList{}, "")
	common.RegisterType(resources, &fin.FiscalYear{}, &fin.FiscalYearList{}, "")
	common.RegisterType(resources, &fin.Currency{}, &fin.CurrencyList{}, "")
	common.RegisterType(resources, &fin.ExchangeRate{}, &fin.ExchangeRateList{}, "")

	// Accounts Payable
	common.RegisterType(resources, &fin.Vendor{}, &fin.VendorList{}, "")
	common.RegisterType(resources, &fin.PurchaseInvoice{}, &fin.PurchaseInvoiceList{}, "")
	common.RegisterType(resources, &fin.PaymentSchedule{}, &fin.PaymentScheduleList{}, "")
	common.RegisterType(resources, &fin.VendorPayment{}, &fin.VendorPaymentList{}, "")
	common.RegisterType(resources, &fin.VendorStatement{}, &fin.VendorStatementList{}, "")

	// Accounts Receivable
	common.RegisterType(resources, &fin.Customer{}, &fin.CustomerList{}, "")
	common.RegisterType(resources, &fin.SalesInvoice{}, &fin.SalesInvoiceList{}, "")
	common.RegisterType(resources, &fin.CustomerPayment{}, &fin.CustomerPaymentList{}, "")
	common.RegisterType(resources, &fin.CreditMemo{}, &fin.CreditMemoList{}, "")
	common.RegisterType(resources, &fin.DunningLetter{}, &fin.DunningLetterList{}, "")

	// Cash Management
	common.RegisterType(resources, &fin.BankAccount{}, &fin.BankAccountList{}, "")
	common.RegisterType(resources, &fin.CashForecast{}, &fin.CashForecastList{}, "")
	common.RegisterType(resources, &fin.FundTransfer{}, &fin.FundTransferList{}, "")
	common.RegisterType(resources, &fin.PettyCash{}, &fin.PettyCashList{}, "")

	// Fixed Assets
	common.RegisterType(resources, &fin.Asset{}, &fin.AssetList{}, "")
	common.RegisterType(resources, &fin.AssetCategory{}, &fin.AssetCategoryList{}, "")

	// Budgeting
	common.RegisterType(resources, &fin.Budget{}, &fin.BudgetList{}, "")
	common.RegisterType(resources, &fin.CapitalExpenditure{}, &fin.CapitalExpenditureList{}, "")
	common.RegisterType(resources, &fin.Forecast{}, &fin.ForecastList{}, "")

	// Tax
	common.RegisterType(resources, &fin.TaxCode{}, &fin.TaxCodeList{}, "")
	common.RegisterType(resources, &fin.TaxJurisdiction{}, &fin.TaxJurisdictionList{}, "")
	common.RegisterType(resources, &fin.TaxRule{}, &fin.TaxRuleList{}, "")
	common.RegisterType(resources, &fin.TaxExemption{}, &fin.TaxExemptionList{}, "")

	// Reports
	common.RegisterType(resources, &fin.FinReport{}, &fin.FinReportList{}, "")
}

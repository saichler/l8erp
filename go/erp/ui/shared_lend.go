package ui

import (
	common "github.com/saichler/l8erp/go/erp/common"
	"github.com/saichler/l8erp/go/types/lend"
	"github.com/saichler/l8types/go/ifs"
)

func registerLendTypes(resources ifs.IResources) {
	// Products
	common.RegisterType(resources, &lend.LendProduct{}, &lend.LendProductList{}, "")

	// Applications
	common.RegisterType(resources, &lend.LendApplication{}, &lend.LendApplicationList{}, "")

	// Loans
	common.RegisterType(resources, &lend.Loan{}, &lend.LoanList{}, "")

	// Credit Lines
	common.RegisterType(resources, &lend.CreditLine{}, &lend.CreditLineList{}, "")

	// Payments
	common.RegisterType(resources, &lend.LendPayment{}, &lend.LendPaymentList{}, "")

	// Collateral
	common.RegisterType(resources, &lend.LendCollateral{}, &lend.LendCollateralList{}, "")
}

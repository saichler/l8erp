package ui

import (
	common "github.com/saichler/l8erp/go/erp/common"
	"github.com/saichler/l8erp/go/types/prj"
	"github.com/saichler/l8types/go/ifs"
)

func registerPrjTypes(resources ifs.IResources) {
	// Planning
	common.RegisterType(resources, &prj.PrjProject{}, &prj.PrjProjectList{}, "")
	common.RegisterType(resources, &prj.PrjProjectTemplate{}, &prj.PrjProjectTemplateList{}, "")

	// Resources
	common.RegisterType(resources, &prj.PrjResourcePool{}, &prj.PrjResourcePoolList{}, "")
	common.RegisterType(resources, &prj.PrjResource{}, &prj.PrjResourceList{}, "")
	common.RegisterType(resources, &prj.PrjAllocation{}, &prj.PrjAllocationList{}, "")
	common.RegisterType(resources, &prj.PrjBooking{}, &prj.PrjBookingList{}, "")
	common.RegisterType(resources, &prj.PrjCapacityPlan{}, &prj.PrjCapacityPlanList{}, "")
	common.RegisterType(resources, &prj.PrjUtilization{}, &prj.PrjUtilizationList{}, "")

	// Time & Expense
	common.RegisterType(resources, &prj.PrjTimesheet{}, &prj.PrjTimesheetList{}, "")
	common.RegisterType(resources, &prj.PrjExpenseReport{}, &prj.PrjExpenseReportList{}, "")
	common.RegisterType(resources, &prj.PrjApprovalRule{}, &prj.PrjApprovalRuleList{}, "")
	common.RegisterType(resources, &prj.PrjExpenseCategory{}, &prj.PrjExpenseCategoryList{}, "")
	common.RegisterType(resources, &prj.PrjExpensePolicy{}, &prj.PrjExpensePolicyList{}, "")

	// Billing
	common.RegisterType(resources, &prj.PrjBillingRate{}, &prj.PrjBillingRateList{}, "")
	common.RegisterType(resources, &prj.PrjBillingSchedule{}, &prj.PrjBillingScheduleList{}, "")
	common.RegisterType(resources, &prj.PrjProjectInvoice{}, &prj.PrjProjectInvoiceList{}, "")
	common.RegisterType(resources, &prj.PrjRevenueRecognition{}, &prj.PrjRevenueRecognitionList{}, "")
	common.RegisterType(resources, &prj.PrjProjectBudget{}, &prj.PrjProjectBudgetList{}, "")

	// Analytics
	common.RegisterType(resources, &prj.PrjStatusReport{}, &prj.PrjStatusReportList{}, "")
	common.RegisterType(resources, &prj.PrjPortfolioView{}, &prj.PrjPortfolioViewList{}, "")
	common.RegisterType(resources, &prj.PrjProjectKPI{}, &prj.PrjProjectKPIList{}, "")
	// Reports
	common.RegisterType(resources, &prj.PrjReport{}, &prj.PrjReportList{}, "")
}

package ui

import (
	common "github.com/saichler/l8erp/go/erp/common"
	"github.com/saichler/l8erp/go/types/sales"
	"github.com/saichler/l8types/go/ifs"
)

func registerSalesTypes(resources ifs.IResources) {
	// Customer Management
	common.RegisterType(resources, &sales.SalesCustomerHierarchy{}, &sales.SalesCustomerHierarchyList{}, "")
	common.RegisterType(resources, &sales.SalesCustomerSegment{}, &sales.SalesCustomerSegmentList{}, "")
	common.RegisterType(resources, &sales.SalesCustomerContract{}, &sales.SalesCustomerContractList{}, "")
	common.RegisterType(resources, &sales.SalesPartnerChannel{}, &sales.SalesPartnerChannelList{}, "")

	// Orders
	common.RegisterType(resources, &sales.SalesQuotation{}, &sales.SalesQuotationList{}, "")
	common.RegisterType(resources, &sales.SalesOrder{}, &sales.SalesOrderList{}, "")
	common.RegisterType(resources, &sales.SalesReturnOrder{}, &sales.SalesReturnOrderList{}, "")

	// Pricing
	common.RegisterType(resources, &sales.SalesPriceList{}, &sales.SalesPriceListList{}, "")
	common.RegisterType(resources, &sales.SalesDiscountRule{}, &sales.SalesDiscountRuleList{}, "")
	common.RegisterType(resources, &sales.SalesPromotionalPrice{}, &sales.SalesPromotionalPriceList{}, "")

	// Shipping and Delivery
	common.RegisterType(resources, &sales.SalesDeliveryOrder{}, &sales.SalesDeliveryOrderList{}, "")

	// Billing
	common.RegisterType(resources, &sales.SalesBillingSchedule{}, &sales.SalesBillingScheduleList{}, "")
	common.RegisterType(resources, &sales.SalesRevenueSchedule{}, &sales.SalesRevenueScheduleList{}, "")

	// Analytics
	common.RegisterType(resources, &sales.SalesTarget{}, &sales.SalesTargetList{}, "")
	common.RegisterType(resources, &sales.SalesTerritory{}, &sales.SalesTerritoryList{}, "")
	common.RegisterType(resources, &sales.SalesCommissionPlan{}, &sales.SalesCommissionPlanList{}, "")
	common.RegisterType(resources, &sales.SalesForecast{}, &sales.SalesForecastList{}, "")
	// Reports
	common.RegisterType(resources, &sales.SalesReport{}, &sales.SalesReportList{}, "")
}

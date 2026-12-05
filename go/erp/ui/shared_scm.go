package ui

import (
	common "github.com/saichler/l8erp/go/erp/common"
	"github.com/saichler/l8erp/go/types/scm"
	"github.com/saichler/l8types/go/ifs"
)

func registerScmTypes(resources ifs.IResources) {
	// Procurement
	common.RegisterType(resources, &scm.ScmPurchaseRequisition{}, &scm.ScmPurchaseRequisitionList{}, "")
	common.RegisterType(resources, &scm.ScmRequestForQuotation{}, &scm.ScmRequestForQuotationList{}, "")
	common.RegisterType(resources, &scm.ScmPurchaseOrder{}, &scm.ScmPurchaseOrderList{}, "")
	common.RegisterType(resources, &scm.ScmBlanketOrder{}, &scm.ScmBlanketOrderList{}, "")
	common.RegisterType(resources, &scm.ScmSupplierScorecard{}, &scm.ScmSupplierScorecardList{}, "")

	// Inventory Management
	common.RegisterType(resources, &scm.ScmItem{}, &scm.ScmItemList{}, "")
	common.RegisterType(resources, &scm.ScmItemCategory{}, &scm.ScmItemCategoryList{}, "")
	common.RegisterType(resources, &scm.ScmCycleCount{}, &scm.ScmCycleCountList{}, "")

	// Warehouse Management
	common.RegisterType(resources, &scm.ScmWarehouse{}, &scm.ScmWarehouseList{}, "")
	common.RegisterType(resources, &scm.ScmReceivingOrder{}, &scm.ScmReceivingOrderList{}, "")
	common.RegisterType(resources, &scm.ScmWavePlan{}, &scm.ScmWavePlanList{}, "")
	common.RegisterType(resources, &scm.ScmDockSchedule{}, &scm.ScmDockScheduleList{}, "")

	// Logistics and Transportation
	common.RegisterType(resources, &scm.ScmCarrier{}, &scm.ScmCarrierList{}, "")
	common.RegisterType(resources, &scm.ScmFreightRate{}, &scm.ScmFreightRateList{}, "")
	common.RegisterType(resources, &scm.ScmShipment{}, &scm.ScmShipmentList{}, "")
	common.RegisterType(resources, &scm.ScmRoute{}, &scm.ScmRouteList{}, "")
	common.RegisterType(resources, &scm.ScmLoadPlan{}, &scm.ScmLoadPlanList{}, "")
	common.RegisterType(resources, &scm.ScmReturnAuthorization{}, &scm.ScmReturnAuthorizationList{}, "")

	// Demand Planning
	common.RegisterType(resources, &scm.ScmDemandForecast{}, &scm.ScmDemandForecastList{}, "")
	common.RegisterType(resources, &scm.ScmForecastModel{}, &scm.ScmForecastModelList{}, "")
	common.RegisterType(resources, &scm.ScmDemandPlan{}, &scm.ScmDemandPlanList{}, "")
	common.RegisterType(resources, &scm.ScmPromotionalPlan{}, &scm.ScmPromotionalPlanList{}, "")
	common.RegisterType(resources, &scm.ScmNewProductPlan{}, &scm.ScmNewProductPlanList{}, "")

	// Supply Planning
	common.RegisterType(resources, &scm.ScmMaterialRequirement{}, &scm.ScmMaterialRequirementList{}, "")
	common.RegisterType(resources, &scm.ScmDistributionRequirement{}, &scm.ScmDistributionRequirementList{}, "")
	common.RegisterType(resources, &scm.ScmSupplyPlan{}, &scm.ScmSupplyPlanList{}, "")
	common.RegisterType(resources, &scm.ScmSupplierCollaboration{}, &scm.ScmSupplierCollaborationList{}, "")
	common.RegisterType(resources, &scm.ScmSafetyStock{}, &scm.ScmSafetyStockList{}, "")
	common.RegisterType(resources, &scm.ScmLeadTime{}, &scm.ScmLeadTimeList{}, "")
	// Reports
	common.RegisterType(resources, &scm.ScmReport{}, &scm.ScmReportList{}, "")
}

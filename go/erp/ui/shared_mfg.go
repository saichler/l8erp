package ui

import (
	common "github.com/saichler/l8erp/go/erp/common"
	"github.com/saichler/l8erp/go/types/mfg"
	"github.com/saichler/l8types/go/ifs"
)

func registerMfgTypes(resources ifs.IResources) {
	// Engineering
	common.RegisterType(resources, &mfg.MfgBom{}, &mfg.MfgBomList{}, "")
	common.RegisterType(resources, &mfg.MfgRouting{}, &mfg.MfgRoutingList{}, "")
	common.RegisterType(resources, &mfg.MfgEngChangeOrder{}, &mfg.MfgEngChangeOrderList{}, "")

	// Production
	common.RegisterType(resources, &mfg.MfgWorkOrder{}, &mfg.MfgWorkOrderList{}, "")
	common.RegisterType(resources, &mfg.MfgProductionOrder{}, &mfg.MfgProductionOrderList{}, "")

	// Shop Floor
	common.RegisterType(resources, &mfg.MfgWorkCenter{}, &mfg.MfgWorkCenterList{}, "")
	common.RegisterType(resources, &mfg.MfgWorkCenterCap{}, &mfg.MfgWorkCenterCapList{}, "")
	common.RegisterType(resources, &mfg.MfgShiftSchedule{}, &mfg.MfgShiftScheduleList{}, "")
	common.RegisterType(resources, &mfg.MfgDowntimeEvent{}, &mfg.MfgDowntimeEventList{}, "")

	// Quality
	common.RegisterType(resources, &mfg.MfgQualityPlan{}, &mfg.MfgQualityPlanList{}, "")
	common.RegisterType(resources, &mfg.MfgQualityInspection{}, &mfg.MfgQualityInspectionList{}, "")
	common.RegisterType(resources, &mfg.MfgNCR{}, &mfg.MfgNCRList{}, "")

	// Planning
	common.RegisterType(resources, &mfg.MfgMrpRun{}, &mfg.MfgMrpRunList{}, "")
	common.RegisterType(resources, &mfg.MfgCapacityPlan{}, &mfg.MfgCapacityPlanList{}, "")
	common.RegisterType(resources, &mfg.MfgProdSchedule{}, &mfg.MfgProdScheduleList{}, "")

	// Costing
	common.RegisterType(resources, &mfg.MfgStandardCost{}, &mfg.MfgStandardCostList{}, "")
	common.RegisterType(resources, &mfg.MfgCostRollup{}, &mfg.MfgCostRollupList{}, "")
	common.RegisterType(resources, &mfg.MfgOverhead{}, &mfg.MfgOverheadList{}, "")
	// Reports
	common.RegisterType(resources, &mfg.MfgReport{}, &mfg.MfgReportList{}, "")
}

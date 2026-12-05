package ui

import (
	common "github.com/saichler/l8erp/go/erp/common"
	"github.com/saichler/l8erp/go/types/bi"
	"github.com/saichler/l8erp/go/types/comp"
	"github.com/saichler/l8erp/go/types/doc"
	"github.com/saichler/l8erp/go/types/ecom"
	"github.com/saichler/l8erp/go/types/sys"
	"github.com/saichler/l8types/go/ifs"
	"github.com/saichler/l8types/go/types/l8api"
	l8events "github.com/saichler/l8types/go/types/l8events"
	l8notify "github.com/saichler/l8types/go/types/l8notify"
)

func registerBiTypes(resources ifs.IResources) {
	// Reporting
	common.RegisterType(resources, &bi.BiReport{}, &bi.BiReportList{}, "")
	common.RegisterType(resources, &bi.BiReportTemplate{}, &bi.BiReportTemplateList{}, "")

	// Dashboards
	common.RegisterType(resources, &bi.BiDashboard{}, &bi.BiDashboardList{}, "")
	common.RegisterType(resources, &bi.BiKPI{}, &bi.BiKPIList{}, "")

	// Analytics
	common.RegisterType(resources, &bi.BiDataCube{}, &bi.BiDataCubeList{}, "")
	common.RegisterType(resources, &bi.BiAnalysisModel{}, &bi.BiAnalysisModelList{}, "")
	common.RegisterType(resources, &bi.BiTrendAnalysis{}, &bi.BiTrendAnalysisList{}, "")
	common.RegisterType(resources, &bi.BiScenario{}, &bi.BiScenarioList{}, "")
	common.RegisterType(resources, &bi.BiBenchmark{}, &bi.BiBenchmarkList{}, "")

	// Data Management
	common.RegisterType(resources, &bi.BiDataSource{}, &bi.BiDataSourceList{}, "")
	common.RegisterType(resources, &bi.BiETLJob{}, &bi.BiETLJobList{}, "")
	common.RegisterType(resources, &bi.BiDataQualityRule{}, &bi.BiDataQualityRuleList{}, "")
	common.RegisterType(resources, &bi.BiMasterDataConfig{}, &bi.BiMasterDataConfigList{}, "")
	common.RegisterType(resources, &bi.BiDataGovernance{}, &bi.BiDataGovernanceList{}, "")
}

func registerDocTypes(resources ifs.IResources) {
	// Storage
	common.RegisterType(resources, &doc.DocDocument{}, &doc.DocDocumentList{}, "")
	common.RegisterType(resources, &doc.DocFolder{}, &doc.DocFolderList{}, "")
	common.RegisterType(resources, &doc.DocCategory{}, &doc.DocCategoryList{}, "")
	common.RegisterType(resources, &doc.DocTag{}, &doc.DocTagList{}, "")

	// Workflow
	common.RegisterType(resources, &doc.DocApprovalWorkflow{}, &doc.DocApprovalWorkflowList{}, "")

	// Integration
	common.RegisterType(resources, &doc.DocTemplate{}, &doc.DocTemplateList{}, "")
	common.RegisterType(resources, &doc.DocEmailCapture{}, &doc.DocEmailCaptureList{}, "")
	common.RegisterType(resources, &doc.DocScanJob{}, &doc.DocScanJobList{}, "")

	// Compliance
	common.RegisterType(resources, &doc.DocRetentionPolicy{}, &doc.DocRetentionPolicyList{}, "")
	common.RegisterType(resources, &doc.DocLegalHold{}, &doc.DocLegalHoldList{}, "")
	common.RegisterType(resources, &doc.DocArchiveJob{}, &doc.DocArchiveJobList{}, "")
}

func registerEcomTypes(resources ifs.IResources) {
	// Catalog
	common.RegisterType(resources, &ecom.EcomProduct{}, &ecom.EcomProductList{}, "")
	common.RegisterType(resources, &ecom.EcomCategory{}, &ecom.EcomCategoryList{}, "")
	common.RegisterType(resources, &ecom.EcomAttribute{}, &ecom.EcomAttributeList{}, "")

	// Orders
	common.RegisterType(resources, &ecom.EcomOrder{}, &ecom.EcomOrderList{}, "")
	common.RegisterType(resources, &ecom.EcomReturn{}, &ecom.EcomReturnList{}, "")

	// Customers
	common.RegisterType(resources, &ecom.EcomCustomer{}, &ecom.EcomCustomerList{}, "")
	common.RegisterType(resources, &ecom.EcomWishlist{}, &ecom.EcomWishlistList{}, "")
	common.RegisterType(resources, &ecom.EcomCart{}, &ecom.EcomCartList{}, "")

	// Promotions
	common.RegisterType(resources, &ecom.EcomPromotion{}, &ecom.EcomPromotionList{}, "")
	common.RegisterType(resources, &ecom.EcomCoupon{}, &ecom.EcomCouponList{}, "")
	common.RegisterType(resources, &ecom.EcomPriceRule{}, &ecom.EcomPriceRuleList{}, "")
	common.RegisterType(resources, &ecom.EcomShippingMethod{}, &ecom.EcomShippingMethodList{}, "")
	common.RegisterType(resources, &ecom.EcomPaymentMethod{}, &ecom.EcomPaymentMethodList{}, "")
}

func registerCompTypes(resources ifs.IResources) {
	// Regulatory
	common.RegisterType(resources, &comp.CompRegulation{}, &comp.CompRegulationList{}, "")
	common.RegisterType(resources, &comp.CompCertification{}, &comp.CompCertificationList{}, "")

	// Internal Controls
	common.RegisterType(resources, &comp.CompControl{}, &comp.CompControlList{}, "")
	common.RegisterType(resources, &comp.CompPolicyDocument{}, &comp.CompPolicyDocumentList{}, "")
	common.RegisterType(resources, &comp.CompApprovalMatrix{}, &comp.CompApprovalMatrixList{}, "")

	// Risk Management
	common.RegisterType(resources, &comp.CompRiskRegister{}, &comp.CompRiskRegisterList{}, "")
	common.RegisterType(resources, &comp.CompIncident{}, &comp.CompIncidentList{}, "")
	common.RegisterType(resources, &comp.CompInsurancePolicy{}, &comp.CompInsurancePolicyList{}, "")

	// Audit Management
	common.RegisterType(resources, &comp.CompAuditSchedule{}, &comp.CompAuditScheduleList{}, "")
	common.RegisterType(resources, &comp.CompAuditFinding{}, &comp.CompAuditFindingList{}, "")
	common.RegisterType(resources, &comp.CompComplianceReport{}, &comp.CompComplianceReportList{}, "")
}

func registerSysTypes(resources ifs.IResources) {
	common.RegisterType(resources, &sys.SysModuleConfig{}, &sys.SysModuleConfigList{}, "")
	common.RegisterType(resources, &l8api.L8ImportTemplate{}, &l8api.L8ImportTemplateList{}, "TemplateId")
	common.RegisterType(resources, &l8events.EventRecord{}, &l8events.EventRecordList{}, "EventId")
	common.RegisterType(resources, &l8notify.NotifyRecord{}, &l8notify.NotifyRecordList{}, "NotifyId")
	common.RegisterType(resources, &l8notify.IntegrationConfig{}, &l8notify.IntegrationConfigList{}, "IntegrationId")
	resources.Registry().Register(&l8notify.L8NotificationSet{})
}

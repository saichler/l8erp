package ui

import (
	common "github.com/saichler/l8erp/go/erp/common"
	"github.com/saichler/l8erp/go/types/crm"
	"github.com/saichler/l8types/go/ifs"
)

func registerCrmTypes(resources ifs.IResources) {
	// Lead Management
	common.RegisterType(resources, &crm.CrmLead{}, &crm.CrmLeadList{}, "")
	common.RegisterType(resources, &crm.CrmLeadSource{}, &crm.CrmLeadSourceList{}, "")
	common.RegisterType(resources, &crm.CrmLeadScore{}, &crm.CrmLeadScoreList{}, "")
	common.RegisterType(resources, &crm.CrmLeadAssign{}, &crm.CrmLeadAssignList{}, "")

	// Opportunity Management
	common.RegisterType(resources, &crm.CrmOpportunity{}, &crm.CrmOpportunityList{}, "")
	common.RegisterType(resources, &crm.CrmOppStage{}, &crm.CrmOppStageList{}, "")

	// Account Management
	common.RegisterType(resources, &crm.CrmAccount{}, &crm.CrmAccountList{}, "")
	common.RegisterType(resources, &crm.CrmContact{}, &crm.CrmContactList{}, "")
	common.RegisterType(resources, &crm.CrmInteraction{}, &crm.CrmInteractionList{}, "")
	common.RegisterType(resources, &crm.CrmRelationship{}, &crm.CrmRelationshipList{}, "")

	// Marketing
	common.RegisterType(resources, &crm.CrmCampaign{}, &crm.CrmCampaignList{}, "")
	common.RegisterType(resources, &crm.CrmEmailTemplate{}, &crm.CrmEmailTemplateList{}, "")
	common.RegisterType(resources, &crm.CrmMarketingList{}, &crm.CrmMarketingListList{}, "")

	// Customer Service
	common.RegisterType(resources, &crm.CrmCase{}, &crm.CrmCaseList{}, "")
	common.RegisterType(resources, &crm.CrmKBArticle{}, &crm.CrmKBArticleList{}, "")
	common.RegisterType(resources, &crm.CrmSLA{}, &crm.CrmSLAList{}, "")
	common.RegisterType(resources, &crm.CrmEscalation{}, &crm.CrmEscalationList{}, "")
	common.RegisterType(resources, &crm.CrmSurvey{}, &crm.CrmSurveyList{}, "")

	// Field Service
	common.RegisterType(resources, &crm.CrmServiceOrder{}, &crm.CrmServiceOrderList{}, "")
	common.RegisterType(resources, &crm.CrmTechnician{}, &crm.CrmTechnicianList{}, "")
	common.RegisterType(resources, &crm.CrmServiceContract{}, &crm.CrmServiceContractList{}, "")
	common.RegisterType(resources, &crm.CrmServiceSchedule{}, &crm.CrmServiceScheduleList{}, "")
	// Reports
	common.RegisterType(resources, &crm.CrmReport{}, &crm.CrmReportList{}, "")
}

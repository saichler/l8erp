package ui

import (
	l8aicommon "github.com/saichler/l8ai/go/ai/common"
	"github.com/saichler/l8bus/go/overlay/vnic"
	"github.com/saichler/l8erp/go/erp/common"
	"github.com/saichler/l8erp/go/types/hcm"
	"github.com/saichler/l8logfusion/go/types/l8logf"
	"github.com/saichler/l8types/go/ifs"
)

func CreateVnic(logs bool) ifs.IVNic {
	resources := common.CreateResources("web", logs)

	resources.Introspector().Decorators().AddPrimaryKeyDecorator(&l8logf.L8File{}, "Path", "Name")

	RegisterTypes(resources)

	nic := vnic.NewVirtualNetworkInterface(resources, nil)
	nic.Resources().SysConfig().KeepAliveIntervalSeconds = 60
	nic.Start()
	nic.WaitForConnection()

	return nic
}

func RegisterTypes(resources ifs.IResources) {
	registerHcmTypes(resources)
	registerFinTypes(resources)
	registerScmTypes(resources)
	registerSalesTypes(resources)
	registerMfgTypes(resources)
	registerCrmTypes(resources)
	registerPrjTypes(resources)
	registerBiTypes(resources)
	registerDocTypes(resources)
	registerEcomTypes(resources)
	registerCompTypes(resources)
	registerLendTypes(resources)
	// Chat and the Tanto agent (l8ai, area 81); the security plugin registers
	// the LLM provider/profile types.
	l8aicommon.RegisterTypes(resources)
	registerSysTypes(resources)
}

func registerHcmTypes(resources ifs.IResources) {
	// Core HR
	common.RegisterType(resources, &hcm.Employee{}, &hcm.EmployeeList{}, "")
	common.RegisterType(resources, &hcm.Position{}, &hcm.PositionList{}, "")
	common.RegisterType(resources, &hcm.Job{}, &hcm.JobList{}, "")
	common.RegisterType(resources, &hcm.JobFamily{}, &hcm.JobFamilyList{}, "")
	common.RegisterType(resources, &hcm.Organization{}, &hcm.OrganizationList{}, "")
	common.RegisterType(resources, &hcm.Department{}, &hcm.DepartmentList{}, "")
	common.RegisterType(resources, &hcm.EmployeeDocument{}, &hcm.EmployeeDocumentList{}, "")
	common.RegisterType(resources, &hcm.ComplianceRecord{}, &hcm.ComplianceRecordList{}, "")

	// Payroll
	common.RegisterType(resources, &hcm.PayStructure{}, &hcm.PayStructureList{}, "")
	common.RegisterType(resources, &hcm.PayComponent{}, &hcm.PayComponentList{}, "")
	common.RegisterType(resources, &hcm.PayrollRun{}, &hcm.PayrollRunList{}, "")
	common.RegisterType(resources, &hcm.Payslip{}, &hcm.PayslipList{}, "")
	common.RegisterType(resources, &hcm.TaxWithholding{}, &hcm.TaxWithholdingList{}, "")
	common.RegisterType(resources, &hcm.DirectDeposit{}, &hcm.DirectDepositList{}, "")
	common.RegisterType(resources, &hcm.Garnishment{}, &hcm.GarnishmentList{}, "")
	common.RegisterType(resources, &hcm.YearEndDocument{}, &hcm.YearEndDocumentList{}, "")

	// Benefits
	common.RegisterType(resources, &hcm.BenefitPlan{}, &hcm.BenefitPlanList{}, "")
	common.RegisterType(resources, &hcm.BenefitEnrollment{}, &hcm.BenefitEnrollmentList{}, "")
	common.RegisterType(resources, &hcm.Carrier{}, &hcm.CarrierList{}, "")
	common.RegisterType(resources, &hcm.Dependent{}, &hcm.DependentList{}, "")
	common.RegisterType(resources, &hcm.LifeEvent{}, &hcm.LifeEventList{}, "")
	common.RegisterType(resources, &hcm.COBRAEvent{}, &hcm.COBRAEventList{}, "")

	// Time & Attendance
	common.RegisterType(resources, &hcm.Timesheet{}, &hcm.TimesheetList{}, "")
	common.RegisterType(resources, &hcm.LeaveRequest{}, &hcm.LeaveRequestList{}, "")
	common.RegisterType(resources, &hcm.LeaveBalance{}, &hcm.LeaveBalanceList{}, "")
	common.RegisterType(resources, &hcm.LeavePolicy{}, &hcm.LeavePolicyList{}, "")
	common.RegisterType(resources, &hcm.Shift{}, &hcm.ShiftList{}, "")
	common.RegisterType(resources, &hcm.Schedule{}, &hcm.ScheduleList{}, "")
	common.RegisterType(resources, &hcm.Holiday{}, &hcm.HolidayList{}, "")
	common.RegisterType(resources, &hcm.Absence{}, &hcm.AbsenceList{}, "")

	// Talent
	common.RegisterType(resources, &hcm.PerformanceReview{}, &hcm.PerformanceReviewList{}, "")
	common.RegisterType(resources, &hcm.Goal{}, &hcm.GoalList{}, "")
	common.RegisterType(resources, &hcm.Feedback{}, &hcm.FeedbackList{}, "")
	common.RegisterType(resources, &hcm.CareerPath{}, &hcm.CareerPathList{}, "")
	common.RegisterType(resources, &hcm.SuccessionPlan{}, &hcm.SuccessionPlanList{}, "")
	common.RegisterType(resources, &hcm.JobRequisition{}, &hcm.JobRequisitionList{}, "")
	common.RegisterType(resources, &hcm.Applicant{}, &hcm.ApplicantList{}, "")
	common.RegisterType(resources, &hcm.Application{}, &hcm.ApplicationList{}, "")
	common.RegisterType(resources, &hcm.OnboardingTask{}, &hcm.OnboardingTaskList{}, "")

	// Learning
	common.RegisterType(resources, &hcm.Course{}, &hcm.CourseList{}, "")
	common.RegisterType(resources, &hcm.CourseSession{}, &hcm.CourseSessionList{}, "")
	common.RegisterType(resources, &hcm.CourseEnrollment{}, &hcm.CourseEnrollmentList{}, "")
	common.RegisterType(resources, &hcm.Certification{}, &hcm.CertificationList{}, "")
	common.RegisterType(resources, &hcm.EmployeeCertification{}, &hcm.EmployeeCertificationList{}, "")
	common.RegisterType(resources, &hcm.Skill{}, &hcm.SkillList{}, "")
	common.RegisterType(resources, &hcm.EmployeeSkill{}, &hcm.EmployeeSkillList{}, "")
	common.RegisterType(resources, &hcm.TrainingRecord{}, &hcm.TrainingRecordList{}, "")

	// Compensation
	common.RegisterType(resources, &hcm.SalaryGrade{}, &hcm.SalaryGradeList{}, "")
	common.RegisterType(resources, &hcm.SalaryStructure{}, &hcm.SalaryStructureList{}, "")
	common.RegisterType(resources, &hcm.EmployeeCompensation{}, &hcm.EmployeeCompensationList{}, "")
	common.RegisterType(resources, &hcm.MeritIncrease{}, &hcm.MeritIncreaseList{}, "")
	common.RegisterType(resources, &hcm.MeritCycle{}, &hcm.MeritCycleList{}, "")
	common.RegisterType(resources, &hcm.BonusPlan{}, &hcm.BonusPlanList{}, "")
	common.RegisterType(resources, &hcm.BonusPayment{}, &hcm.BonusPaymentList{}, "")
	common.RegisterType(resources, &hcm.EquityGrant{}, &hcm.EquityGrantList{}, "")
	common.RegisterType(resources, &hcm.CompensationStatement{}, &hcm.CompensationStatementList{}, "")
	common.RegisterType(resources, &hcm.MarketBenchmark{}, &hcm.MarketBenchmarkList{}, "")

	// Reports
	common.RegisterType(resources, &hcm.HcmReport{}, &hcm.HcmReportList{}, "")
}

package aimask

import (
	"strings"
	"testing"

	"github.com/saichler/l8erp/go/types/bi"
	_ "github.com/saichler/l8erp/go/types/comp"
	"github.com/saichler/l8erp/go/types/crm"
	"github.com/saichler/l8erp/go/types/doc"
	"github.com/saichler/l8erp/go/types/ecom"
	_ "github.com/saichler/l8erp/go/types/fin"
	"github.com/saichler/l8erp/go/types/hcm"
	_ "github.com/saichler/l8erp/go/types/lend"
	_ "github.com/saichler/l8erp/go/types/mfg"
	_ "github.com/saichler/l8erp/go/types/prj"
	"github.com/saichler/l8erp/go/types/sales"
	"github.com/saichler/l8erp/go/types/scm"
	_ "github.com/saichler/l8erp/go/types/sys"
	"github.com/saichler/l8reflect/go/reflect/introspecting"
	"github.com/saichler/l8types/go/types/l8reflect"
	"github.com/saichler/l8utils/go/utils/registry"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
)

// The l8ai chat agent masks exactly the fields annotated [(l8reflect.aimask) = true]
// (l8book prime-object.md Rule 8). These are the sensitive fields the docs
// audit found unannotated; each must carry the option in the GENERATED
// descriptors -- i.e. the .proto was annotated AND make-bindings.sh was rerun.
func TestAIMaskAnnotations(t *testing.T) {
	cases := []struct {
		msg    proto.Message
		fields []string
	}{
		{&bi.BiDataSource{}, []string{"username", "connection_params", "connection_string"}},
		{&crm.CrmTechnician{}, []string{"hourly_rate", "overtime_rate"}},
		{&crm.CrmServiceVisit{}, []string{"customer_signature"}},
		{&doc.DocAccessLog{}, []string{"ip_address", "user_agent", "session_id"}},
		{&doc.DocAuditTrail{}, []string{"ip_address", "session_id"}},
		{&doc.DocSignature{}, []string{"ip_address"}},
		{&ecom.EcomCart{}, []string{"ip_address", "user_agent"}},
		{&ecom.EcomOrder{}, []string{"ip_address", "user_agent"}},
		{&hcm.EquityGrant{}, []string{"shares_granted", "shares_vested", "shares_unvested", "shares_exercised"}},
		{&hcm.CompensationStatement{}, []string{"equity_shares"}},
		{&hcm.Employee{}, []string{"nationality", "citizenship", "photo_url", "national_id"}},
		{&hcm.Payslip{}, []string{"employer_contributions"}},
		{&hcm.Applicant{}, []string{"portfolio_url", "resume_url", "cover_letter_url"}},
		{&hcm.TimeEntry{}, []string{"latitude", "longitude", "ip_address"}},
		{&hcm.LeaveRequest{}, []string{"reason"}},
		{&sales.SalesDeliveryConfirm{}, []string{"signature_path"}},
		{&scm.ScmDeliveryProof{}, []string{"received_by", "signature"}},
	}
	for _, c := range cases {
		md := c.msg.ProtoReflect().Descriptor()
		for _, name := range c.fields {
			fd := md.Fields().ByName(protoreflect.Name(name))
			if fd == nil {
				t.Errorf("%s has no field %q", md.FullName(), name)
				continue
			}
			if !aiMasked(fd) {
				t.Errorf("%s.%s is not annotated [(l8reflect.aimask) = true] -- its value reaches the LLM in clear text",
					md.FullName(), name)
			}
		}
	}
}

// Fields the agent must reason over stay unmasked (Rule 8: never mask IDs,
// statuses or counts).
func TestAIMaskLeavesReasoningFieldsAlone(t *testing.T) {
	md := (&hcm.Employee{}).ProtoReflect().Descriptor()
	for _, name := range []string{"employee_id", "employment_status", "department_id"} {
		fd := md.Fields().ByName(protoreflect.Name(name))
		if fd == nil {
			continue
		}
		if aiMasked(fd) {
			t.Errorf("%s.%s is masked but the agent must be able to count/filter on it", md.FullName(), name)
		}
	}
}

func aiMasked(fd protoreflect.FieldDescriptor) bool {
	opts, ok := fd.Options().(*descriptorpb.FieldOptions)
	if !ok || opts == nil {
		return false
	}
	v, ok := proto.GetExtension(opts, l8reflect.E_Aimask).(bool)
	return ok && v
}

// Every aimask field of the l8erp models: 237 fields, the count when the
// annotation moved from (l8ai.AIMask) to (l8reflect.aimask).
func TestAIMaskAnnotationCount(t *testing.T) {
	count := 0
	protoregistry.GlobalFiles.RangeFiles(func(fd protoreflect.FileDescriptor) bool {
		if !erpPackages[string(fd.Package())] {
			return true
		}
		count += maskedFields(fd.Messages())
		return true
	})
	if count != 237 {
		t.Fatalf("expected 237 aimask fields in the l8erp models, got %d", count)
	}
}

// erpPackages are the proto packages of the l8erp models.
var erpPackages = map[string]bool{"bi": true, "comp": true, "crm": true, "doc": true, "ecom": true, "fin": true,
	"hcm": true, "lend": true, "mfg": true, "prj": true, "sales": true, "scm": true, "sys": true}

func maskedFields(messages protoreflect.MessageDescriptors) int {
	count := 0
	for i := 0; i < messages.Len(); i++ {
		md := messages.Get(i)
		fields := md.Fields()
		for j := 0; j < fields.Len(); j++ {
			if aiMasked(fields.Get(j)) {
				count++
			}
		}
		count += maskedFields(md.Messages())
	}
	return count
}

// The introspector gives the chat agent the aimask fields as the Aimask
// decorator of the model's node.
func TestAIMaskOnTheNode(t *testing.T) {
	in := introspecting.NewIntrospect(registry.NewRegistry())
	node, err := in.Inspect(&hcm.Employee{})
	if err != nil {
		t.Fatal(err)
	}
	fields, err := in.Fields(node, l8reflect.L8DecoratorType_Aimask)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(","+strings.Join(fields, ",")+",", ",NationalId,") {
		t.Fatalf("expected NationalId in the Aimask decorator of Employee, got %v", fields)
	}
}

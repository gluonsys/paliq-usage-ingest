package costs

import (
	"testing"
)

func TestBuildUsageTableQuery(t *testing.T) {
	query := "count(distinct (vcpuID)) where attributes->>'vcpu_id'<'cpu_id_g116155'"
	expected := "select (count(distinct (vcpuID)))::double precision from usages where company_id=%d and external_customer_id='%s' and attributes->>'vcpu_id'<'cpu_id_g116155'"
	builtQuery := buildAllowanceQuery(query)
	if builtQuery != expected {
		t.Fatalf("expected %s and got %s", expected, builtQuery)
	}

	queryWithoutWhere := "count(distinct (vcpuID)) attributes->>'vcpu_id'<'cpu_id_g116155'"
	expected = "select 0.0::double precision"
	builtQuery = buildAllowanceQuery(queryWithoutWhere)
	if builtQuery != expected {
		t.Fatalf("expected %s and got %s", expected, builtQuery)
	}
}

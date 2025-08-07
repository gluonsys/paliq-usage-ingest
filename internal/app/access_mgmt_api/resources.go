package access_mgmt_api

//TODO Later, it should use these to setup the policy documents and update. FOr now, we are just copying over the json document from the IAM group that has write access.
var (
	resources = map[string]string{
		"get-latest-bill":   "arn:aws:execute-api:%s:%s:*/*/GET/get-latest-bill/*/*",
		"get-summary-bills": "arn:aws:execute-api:%s:%s:*/*/GET/get-summary-bills/*/*",
	}
)

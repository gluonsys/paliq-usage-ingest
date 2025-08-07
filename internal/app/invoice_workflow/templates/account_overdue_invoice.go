package templates

import "paliq-usage/internal/pkg/entities"

const accountOverdueInvoiceSubject = `Overdue Invoice {{.BillNumber}}`

const accountOverdueInvoiceHtml = `Hello {{.Name}},
You have an overdue invoice.
`

const accountOverdueInvoiceText = `Hello {{.Name}},
You have an overdue invoice.
`

var AccountOverdueInvoice = entities.EmailTemplate{
	TemplateName:           "account_overdue_invoice",
	SubjectTemplate:        accountOverdueInvoiceSubject,
	HtmlTemplate:           accountOverdueInvoiceHtml,
	TextTemplate:           accountOverdueInvoiceText,
	SubjectWrapperTemplate: subjectWrapper,
	HtmlWrapperTemplate:    htmlWrapper,
	TextWrapperTemplate:    textWrapper,
}

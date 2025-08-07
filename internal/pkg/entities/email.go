package entities

type EmailTemplate struct {
	TemplateName           string
	SubjectTemplate        string
	HtmlTemplate           string
	TextTemplate           string
	SubjectWrapperTemplate string
	HtmlWrapperTemplate    string
	TextWrapperTemplate    string
}

type EmailWrapper struct {
	Content string
	Brand   string
	// add any branding information
}

type EmailAttachment struct {
	Name string
	Data []byte
}

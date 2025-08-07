package external_communicator

import log "github.com/sirupsen/logrus"

func (ec *ExternalCommunicator) sendMail(emailTemplate string, addressees []string) error {
	log.Infof(" Sending email..%s,  to %s", emailTemplate, addressees)
	return nil
}

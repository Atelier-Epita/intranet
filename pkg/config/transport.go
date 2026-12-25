package config

import (
	"errors"
	"fmt"
)

// TLS holds the client TLS settings of a dependency.
type TLS struct {
	Enabled bool
	// CAFile is a PEM bundle replacing the system authorities, "" to keep them.
	CAFile string
	// ServerName overrides the host name checked in the certificate.
	ServerName string
	// CertFile and KeyFile are an optional client certificate.
	CertFile, KeyFile string
}

// LoadTLS reads <prefix>_TLS, _CA_FILE, _TLS_SERVER_NAME, _CLIENT_CERT_FILE and _CLIENT_KEY_FILE.
func LoadTLS(l *Loader, prefix string) TLS {
	t := TLS{
		Enabled: l.Bool(prefix+"_TLS", false), CAFile: l.String(prefix+"_CA_FILE", ""),
		ServerName: l.String(prefix+"_TLS_SERVER_NAME", ""),
		CertFile:   l.String(prefix+"_CLIENT_CERT_FILE", ""), KeyFile: l.String(prefix+"_CLIENT_KEY_FILE", ""),
	}
	if !t.Enabled && t != (TLS{}) {
		l.errs = append(l.errs, fmt.Errorf("%s_TLS must be true to use the other %s TLS settings", prefix, prefix))
	}
	if (t.CertFile == "") != (t.KeyFile == "") {
		l.errs = append(l.errs, fmt.Errorf("%s_CLIENT_CERT_FILE and %s_CLIENT_KEY_FILE go together", prefix, prefix))
	}
	return t
}

// Kafka holds the connection settings of the brokers.
type Kafka struct {
	Brokers []string
	TLS     TLS
	// Username and Password enable SASL SCRAM-SHA-512.
	Username, Password string
}

// LoadKafka reads the KAFKA_* settings.
func LoadKafka(l *Loader) Kafka {
	k := Kafka{
		Brokers: l.List("KAFKA_BROKERS", []string{"localhost:19092"}), TLS: LoadTLS(l, "KAFKA"),
		Username: l.String("KAFKA_SASL_USERNAME", ""), Password: l.String("KAFKA_SASL_PASSWORD", ""),
	}
	if (k.Username == "") != (k.Password == "") {
		l.errs = append(l.errs, errors.New("KAFKA_SASL_USERNAME and KAFKA_SASL_PASSWORD go together"))
	}
	return k
}

// RequireSecure returns err in production, unless ALLOW_INSECURE_INTERNAL is set.
func (c Common) RequireSecure(secure bool, err string) error {
	if secure || !c.IsProduction() || c.AllowInsecureInternal {
		return nil
	}
	return errors.New(err + ", or ALLOW_INSECURE_INTERNAL=true when the network encrypts and restricts these connections")
}

// ValidateKafka requires TLS and authentication in production: consumers trust what they read.
func (c Common) ValidateKafka(k Kafka) error {
	return c.RequireSecure(k.TLS.Enabled && k.Username != "",
		"production needs KAFKA_TLS, KAFKA_SASL_USERNAME and KAFKA_SASL_PASSWORD")
}

// ValidateServiceKeys requires one key per service in production.
func (c Common) ValidateServiceKeys(keys []string) error {
	if c.IsProduction() && len(keys) == 0 {
		return errors.New("PRINCIPAL_SERVICE_KEYS is required in production")
	}
	return nil
}

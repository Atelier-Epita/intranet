package config

import "testing"

func TestLoadKafka(t *testing.T) {
	for k, v := range map[string]string{
		"KAFKA_BROKERS": "a:1,b:2", "KAFKA_TLS": "true", "KAFKA_CA_FILE": "/ca.pem", "KAFKA_TLS_SERVER_NAME": "kafka",
		"KAFKA_SASL_USERNAME": "svc", "KAFKA_SASL_PASSWORD": "pw",
	} {
		t.Setenv(k, v)
	}
	var l Loader
	k := LoadKafka(&l)
	if l.Err() != nil || len(k.Brokers) != 2 || k.TLS != (TLS{Enabled: true, CAFile: "/ca.pem", ServerName: "kafka"}) ||
		k.Username != "svc" || k.Password != "pw" {
		t.Fatalf("%+v %v", k, l.Err())
	}
	for name, env := range map[string]map[string]string{
		"password alone":    {"KAFKA_SASL_USERNAME": ""},
		"CA without TLS":    {"KAFKA_TLS": "false"},
		"certificate alone": {"KAFKA_CLIENT_CERT_FILE": "/c.pem"},
	} {
		t.Run(name, func(t *testing.T) {
			for k, v := range env {
				t.Setenv(k, v)
			}
			var l Loader
			if LoadKafka(&l); l.Err() == nil {
				t.Fatal("accepted")
			}
		})
	}
}

// TestValidateProduction: production refuses clear Kafka and shared signing keys, unless told otherwise.
func TestValidateProduction(t *testing.T) {
	secure := Kafka{TLS: TLS{Enabled: true}, Username: "u", Password: "p"}
	keys := []string{"a=b"}
	for name, c := range map[string]struct {
		b  Backend
		ok bool
	}{
		"development":     {Backend{Common: Common{Env: EnvDevelopment}}, true},
		"secure":          {Backend{Common: Common{Env: EnvProduction}, Kafka: secure, PrincipalServiceKeys: keys}, true},
		"clear":           {Backend{Common: Common{Env: EnvProduction}, Kafka: Kafka{Username: "u"}, PrincipalServiceKeys: keys}, false},
		"unauthenticated": {Backend{Common: Common{Env: EnvProduction}, Kafka: Kafka{TLS: secure.TLS}, PrincipalServiceKeys: keys}, false},
		"allowed clear":   {Backend{Common: Common{Env: EnvProduction, AllowInsecureInternal: true}, PrincipalServiceKeys: keys}, true},
		"no service keys": {Backend{Common: Common{Env: EnvProduction, AllowInsecureInternal: true}, Kafka: secure}, false},
	} {
		if err := c.b.Validate(); (err == nil) != c.ok {
			t.Errorf("%s: %v", name, err)
		}
	}
}

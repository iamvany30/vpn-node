package manager

import (
	"encoding/json"
	"strings"
	"vpn-node/database"
)

type SingBoxConfig struct {
	Log          map[string]string        `json:"log"`
	Inbounds     []map[string]interface{} `json:"inbounds"`
	Outbounds    []map[string]interface{} `json:"outbounds"`
	Route        map[string]interface{}   `json:"route,omitempty"`
	Experimental map[string]interface{}   `json:"experimental,omitempty"`
}

func GenerateConfigJSON() ([]byte, error) {
		vlessPort := database.GetSetting("vless_port", "8443")
	vlessGrpcPort := database.GetSetting("vless_grpc_port", "8447")
	hysteriaPort := database.GetSetting("hysteria_port", "8444")
	tuicPort := database.GetSetting("tuic_port", "8445")
	naivePort := database.GetSetting("naive_port", "8446")
	
	realitySNI := database.GetSetting("reality_sni", "microsoft.com")
	realityPrivateKey := database.GetSetting("reality_private_key", "")
	realityShortID := database.GetSetting("reality_short_id", "")
	hysteriaObfs := database.GetSetting("hysteria_obfs", "ObfsSecretPass123")

	rows, err := database.DB.Query("SELECT name, vless_uuid, hysteria2_password, allowed_protocols FROM users WHERE is_active = 1")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var vlessUsers []map[string]interface{}
	var hysteriaUsers []map[string]interface{}
	var tuicUsers []map[string]interface{}
	var naiveUsers []map[string]interface{}
	var activeUserNames []string

	for rows.Next() {
		var name, uuid, password, allowedProtos string
		if err := rows.Scan(&name, &uuid, &password, &allowedProtos); err != nil {
			return nil, err
		}

		isVless := strings.Contains(allowedProtos, "vless")
		isHy2 := strings.Contains(allowedProtos, "hysteria2")
		isTuic := strings.Contains(allowedProtos, "tuic")
		isNaive := strings.Contains(allowedProtos, "naive")

		if isVless {
			vlessUsers = append(vlessUsers, map[string]interface{}{
				"name": name,
				"uuid": uuid,
				"flow": "xtls-rprx-vision",
			})
		}
		if isHy2 {
			hysteriaUsers = append(hysteriaUsers, map[string]interface{}{
				"name":     name,
				"password": password,
			})
		}
		if isTuic {
			tuicUsers = append(tuicUsers, map[string]interface{}{
				"name":     name,
				"uuid":     uuid,
				"password": password,
			})
		}
		if isNaive {
			naiveUsers = append(naiveUsers, map[string]interface{}{
				"username": name,
				"password": password,
			})
		}
		activeUserNames = append(activeUserNames, name)
	}

	inbounds := []map[string]interface{}{}

		if len(vlessUsers) > 0 {
		inbounds = append(inbounds, map[string]interface{}{
			"type":        "vless",
			"tag":         "vless-in",
			"listen":      "0.0.0.0",
			"listen_port": vlessPort,
			"users":       vlessUsers,
			"tls": map[string]interface{}{
				"enabled":     true,
				"server_name": realitySNI,
				"reality": map[string]interface{}{
					"enabled": true,
					"handshake": map[string]interface{}{
						"server":      "microsoft.com",
						"server_port": 443,
					},
					"private_key": realityPrivateKey,
					"short_id":    []string{realityShortID},
				},
			},
		})

				inbounds = append(inbounds, map[string]interface{}{
			"type":        "vless",
			"tag":         "vless-grpc-in",
			"listen":      "0.0.0.0",
			"listen_port": vlessGrpcPort,
			"users":       vlessUsers,
			"tls": map[string]interface{}{
				"enabled":     true,
				"server_name": realitySNI,
				"reality": map[string]interface{}{
					"enabled": true,
					"handshake": map[string]interface{}{
						"server":      "microsoft.com",
						"server_port": 443,
					},
					"private_key": realityPrivateKey,
					"short_id":    []string{realityShortID},
				},
			},
			"transport": map[string]interface{}{
				"type":         "grpc",
				"service_name": "grpc-service",
			},
		})
	}

		if len(hysteriaUsers) > 0 {
		inbounds = append(inbounds, map[string]interface{}{
			"type":        "hysteria2",
			"tag":         "hy2-in",
			"listen":      "0.0.0.0",
			"listen_port": hysteriaPort,
			"users":       hysteriaUsers,
			"obfs": map[string]interface{}{
				"type":     "salamander",
				"password": hysteriaObfs,
			},
			"tls": map[string]interface{}{
				"enabled":          true,
				"certificate_path": "server.crt",
				"key_path":         "server.key",
			},
		})
	}

		if len(tuicUsers) > 0 {
		inbounds = append(inbounds, map[string]interface{}{
			"type":               "tuic",
			"tag":                "tuic-in",
			"listen":             "0.0.0.0",
			"listen_port":        tuicPort,
			"users":              tuicUsers,
			"congestion_control": "bbr",
			"zero_rtt_handshake": false,
			"tls": map[string]interface{}{
				"enabled":          true,
				"certificate_path": "server.crt",
				"key_path":         "server.key",
				"alpn":             []string{"h3"},
			},
		})
	}

		if len(naiveUsers) > 0 {
		inbounds = append(inbounds, map[string]interface{}{
			"type":        "naive",
			"tag":         "naive-in",
			"listen":      "0.0.0.0",
			"listen_port": naivePort,
			"users":       naiveUsers,
			"tls": map[string]interface{}{
				"enabled":          true,
				"certificate_path": "server.crt",
				"key_path":         "server.key",
			},
		})
	}

	cfg := SingBoxConfig{
		Log: map[string]string{
			"level": "info",
		},
		Inbounds: inbounds,
		Outbounds: []map[string]interface{}{
			{"type": "direct", "tag": "direct"},
			{"type": "block", "tag": "blocked"},
		},
		Experimental: map[string]interface{}{
			"v2ray_api": map[string]interface{}{
				"listen": "127.0.0.1:10085",
				"stats": map[string]interface{}{
					"enabled": true,
					"users":   activeUserNames,
				},
			},
		},
	}

	return json.MarshalIndent(cfg, "", "  ")
}
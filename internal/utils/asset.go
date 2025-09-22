package utils

import "os"

var AppURL string

func InitAppURL() {
    AppURL = os.Getenv("APP_URL")
}

func Asset(path string) string {
    if path == "" {
        return ""
    }
    return AppURL + "/" + path
}

func AssetPtr(s *string ) *string {
    if s == nil || *s == "" {
        return nil
    }
    url := Asset(*s)
    return &url
}
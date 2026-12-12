package client

//
// rest api .. https://jfrog.com/help/r/jfrog-rest-apis
//

import (
	//"time"
)

type ArtifactoryStorage struct {
	Organization	string	`json:"organization"`
	Project			string	`json:"project"`
	Type			string	`json:"type"`
	System			string	`json:"system"`
	BaseUrl			string	`json:"baseUrl"`
	RootUrl			string	`json:"rootUrl"`
	Versions		map[string]string	`json:"versions"`
	Repositories	[]ArtifactoryRepository	`json:"repositories"`
}	
type ArtifactoryServerInfo struct {
	Status			string	`json:"status"`
	Version			string	`json:"version"`
}	
type ArtifactoryRepository struct {
	Key          	string `json:"key"`
	Description     string `json:"description"`
	Type          	string `json:"type"`
	Url   			string `json:"url"`
	PackageType     string `json:"packageType"`
	Artifacts     	ArtifactoryArtifact `json:"artifacts"`
}
type ArtifactoryArtifact struct {
	Path     		string `json:"path"`
	Uri          	string `json:"uri"`
	Created         string `json:"created"`
	CreatedBy       string `json:"createdBy"`
	LastModified   	string `json:"lastModified"`
	ModifiedBy   	string `json:"modifiedBy"`
	LastUpdated     string `json:"lastUpdated"`
	Folder     		bool `json:"folder"`
	Children     	[]ArtifactoryArtifact `json:"children"`
	Properties		map[string][]string	`json:"properties"`
}
type ArtifactoryProperties struct {
	// JFrog's uri of the item; read from "path" until 2026-12-11, which the
	// answer does not hold
	Uri     		string `json:"uri"`
	Properties		map[string][]string	`json:"properties"`
}

// ArtifactoryChild is a folder or file directly below a folder: its path,
// the repository first, whether it is a folder, the date of its last change
// and who made it.
type ArtifactoryChild struct {
	Path         string `json:"path"`
	Folder       bool   `json:"folder"`
	LastModified string `json:"lastModified"`
	ModifiedBy   string `json:"modifiedBy"`
}

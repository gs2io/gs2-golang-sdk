/*
Copyright 2016 Game Server Services, Inc. or its affiliates. All Rights
Reserved.

Licensed under the Apache License, Version 2.0 (the "License").
You may not use this file except in compliance with the License.
A copy of the License is located at

 http://www.apache.org/licenses/LICENSE-2.0

or in the "license" file accompanying this file. This file is distributed
on an "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either
express or implied. See the License for the specific language governing
permissions and limitations under the License.
*/

package log

import (
	"encoding/json"
	"strconv"

	"github.com/gs2io/gs2-golang-sdk/core"
)

type DescribeNamespacesRequest struct {
	ContextStack *string `json:"contextStack"`
	PageToken    *string `json:"pageToken"`
	Limit        *int32  `json:"limit"`
	DryRun       *bool   `json:"dryRun"`
}

func (p *DescribeNamespacesRequest) UnmarshalJSON(data []byte) error {
	str := string(data)
	if len(str) == 0 {
		*p = DescribeNamespacesRequest{}
		return nil
	}
	if str[0] == '"' {
		var strVal string
		err := json.Unmarshal(data, &strVal)
		if err != nil {
			return err
		}
		str = strVal
	}
	if str == "null" {
		*p = DescribeNamespacesRequest{}
	} else {
		*p = DescribeNamespacesRequest{}
		d := map[string]*json.RawMessage{}
		if err := json.Unmarshal([]byte(str), &d); err != nil {
			return err
		}
		if v, ok := d["pageToken"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.PageToken = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.PageToken = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.PageToken = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.PageToken = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.PageToken = &strValue
				default:
					_ = json.Unmarshal(*v, &p.PageToken)
				}
			}
		}
		if v, ok := d["limit"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Limit)
		}
	}
	return nil
}

func NewDescribeNamespacesRequestFromJson(data string) (DescribeNamespacesRequest, error) {
	req := DescribeNamespacesRequest{}
	err := json.Unmarshal([]byte(data), &req)
	if err != nil {
		return DescribeNamespacesRequest{}, err
	}
	return req, nil
}

func NewDescribeNamespacesRequestFromDict(data map[string]interface{}) DescribeNamespacesRequest {
	return DescribeNamespacesRequest{
		PageToken: func() *string {
			v, ok := data["pageToken"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["pageToken"])
		}(),
		Limit: func() *int32 {
			v, ok := data["limit"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt32(data["limit"])
		}(),
	}
}

func (p DescribeNamespacesRequest) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"pageToken": p.PageToken,
		"limit":     p.Limit,
	}
}

func (p DescribeNamespacesRequest) Pointer() *DescribeNamespacesRequest {
	return &p
}

type CreateNamespaceRequest struct {
	ContextStack         *string `json:"contextStack"`
	Name                 *string `json:"name"`
	Description          *string `json:"description"`
	Type                 *string `json:"type"`
	GcpCredentialJson    *string `json:"gcpCredentialJson"`
	BigQueryDatasetName  *string `json:"bigQueryDatasetName"`
	LogExpireDays        *int32  `json:"logExpireDays"`
	AwsRegion            *string `json:"awsRegion"`
	AwsAccessKeyId       *string `json:"awsAccessKeyId"`
	AwsSecretAccessKey   *string `json:"awsSecretAccessKey"`
	FirehoseStreamName   *string `json:"firehoseStreamName"`
	FirehoseCompressData *string `json:"firehoseCompressData"`
	DryRun               *bool   `json:"dryRun"`
}

func (p *CreateNamespaceRequest) UnmarshalJSON(data []byte) error {
	str := string(data)
	if len(str) == 0 {
		*p = CreateNamespaceRequest{}
		return nil
	}
	if str[0] == '"' {
		var strVal string
		err := json.Unmarshal(data, &strVal)
		if err != nil {
			return err
		}
		str = strVal
	}
	if str == "null" {
		*p = CreateNamespaceRequest{}
	} else {
		*p = CreateNamespaceRequest{}
		d := map[string]*json.RawMessage{}
		if err := json.Unmarshal([]byte(str), &d); err != nil {
			return err
		}
		if v, ok := d["name"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.Name = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.Name = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.Name = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.Name = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.Name = &strValue
				default:
					_ = json.Unmarshal(*v, &p.Name)
				}
			}
		}
		if v, ok := d["description"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.Description = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.Description = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.Description = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.Description = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.Description = &strValue
				default:
					_ = json.Unmarshal(*v, &p.Description)
				}
			}
		}
		if v, ok := d["type"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.Type = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.Type = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.Type = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.Type = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.Type = &strValue
				default:
					_ = json.Unmarshal(*v, &p.Type)
				}
			}
		}
		if v, ok := d["gcpCredentialJson"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.GcpCredentialJson = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.GcpCredentialJson = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.GcpCredentialJson = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.GcpCredentialJson = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.GcpCredentialJson = &strValue
				default:
					_ = json.Unmarshal(*v, &p.GcpCredentialJson)
				}
			}
		}
		if v, ok := d["bigQueryDatasetName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.BigQueryDatasetName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.BigQueryDatasetName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.BigQueryDatasetName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.BigQueryDatasetName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.BigQueryDatasetName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.BigQueryDatasetName)
				}
			}
		}
		if v, ok := d["logExpireDays"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.LogExpireDays)
		}
		if v, ok := d["awsRegion"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.AwsRegion = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.AwsRegion = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.AwsRegion = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.AwsRegion = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.AwsRegion = &strValue
				default:
					_ = json.Unmarshal(*v, &p.AwsRegion)
				}
			}
		}
		if v, ok := d["awsAccessKeyId"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.AwsAccessKeyId = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.AwsAccessKeyId = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.AwsAccessKeyId = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.AwsAccessKeyId = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.AwsAccessKeyId = &strValue
				default:
					_ = json.Unmarshal(*v, &p.AwsAccessKeyId)
				}
			}
		}
		if v, ok := d["awsSecretAccessKey"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.AwsSecretAccessKey = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.AwsSecretAccessKey = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.AwsSecretAccessKey = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.AwsSecretAccessKey = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.AwsSecretAccessKey = &strValue
				default:
					_ = json.Unmarshal(*v, &p.AwsSecretAccessKey)
				}
			}
		}
		if v, ok := d["firehoseStreamName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.FirehoseStreamName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.FirehoseStreamName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.FirehoseStreamName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.FirehoseStreamName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.FirehoseStreamName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.FirehoseStreamName)
				}
			}
		}
		if v, ok := d["firehoseCompressData"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.FirehoseCompressData = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.FirehoseCompressData = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.FirehoseCompressData = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.FirehoseCompressData = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.FirehoseCompressData = &strValue
				default:
					_ = json.Unmarshal(*v, &p.FirehoseCompressData)
				}
			}
		}
	}
	return nil
}

func NewCreateNamespaceRequestFromJson(data string) (CreateNamespaceRequest, error) {
	req := CreateNamespaceRequest{}
	err := json.Unmarshal([]byte(data), &req)
	if err != nil {
		return CreateNamespaceRequest{}, err
	}
	return req, nil
}

func NewCreateNamespaceRequestFromDict(data map[string]interface{}) CreateNamespaceRequest {
	return CreateNamespaceRequest{
		Name: func() *string {
			v, ok := data["name"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["name"])
		}(),
		Description: func() *string {
			v, ok := data["description"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["description"])
		}(),
		Type: func() *string {
			v, ok := data["type"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["type"])
		}(),
		GcpCredentialJson: func() *string {
			v, ok := data["gcpCredentialJson"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["gcpCredentialJson"])
		}(),
		BigQueryDatasetName: func() *string {
			v, ok := data["bigQueryDatasetName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["bigQueryDatasetName"])
		}(),
		LogExpireDays: func() *int32 {
			v, ok := data["logExpireDays"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt32(data["logExpireDays"])
		}(),
		AwsRegion: func() *string {
			v, ok := data["awsRegion"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["awsRegion"])
		}(),
		AwsAccessKeyId: func() *string {
			v, ok := data["awsAccessKeyId"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["awsAccessKeyId"])
		}(),
		AwsSecretAccessKey: func() *string {
			v, ok := data["awsSecretAccessKey"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["awsSecretAccessKey"])
		}(),
		FirehoseStreamName: func() *string {
			v, ok := data["firehoseStreamName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["firehoseStreamName"])
		}(),
		FirehoseCompressData: func() *string {
			v, ok := data["firehoseCompressData"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["firehoseCompressData"])
		}(),
	}
}

func (p CreateNamespaceRequest) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"name":                 p.Name,
		"description":          p.Description,
		"type":                 p.Type,
		"gcpCredentialJson":    p.GcpCredentialJson,
		"bigQueryDatasetName":  p.BigQueryDatasetName,
		"logExpireDays":        p.LogExpireDays,
		"awsRegion":            p.AwsRegion,
		"awsAccessKeyId":       p.AwsAccessKeyId,
		"awsSecretAccessKey":   p.AwsSecretAccessKey,
		"firehoseStreamName":   p.FirehoseStreamName,
		"firehoseCompressData": p.FirehoseCompressData,
	}
}

func (p CreateNamespaceRequest) Pointer() *CreateNamespaceRequest {
	return &p
}

type GetNamespaceStatusRequest struct {
	ContextStack  *string `json:"contextStack"`
	NamespaceName *string `json:"namespaceName"`
	DryRun        *bool   `json:"dryRun"`
}

func (p *GetNamespaceStatusRequest) UnmarshalJSON(data []byte) error {
	str := string(data)
	if len(str) == 0 {
		*p = GetNamespaceStatusRequest{}
		return nil
	}
	if str[0] == '"' {
		var strVal string
		err := json.Unmarshal(data, &strVal)
		if err != nil {
			return err
		}
		str = strVal
	}
	if str == "null" {
		*p = GetNamespaceStatusRequest{}
	} else {
		*p = GetNamespaceStatusRequest{}
		d := map[string]*json.RawMessage{}
		if err := json.Unmarshal([]byte(str), &d); err != nil {
			return err
		}
		if v, ok := d["namespaceName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.NamespaceName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.NamespaceName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.NamespaceName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.NamespaceName)
				}
			}
		}
	}
	return nil
}

func NewGetNamespaceStatusRequestFromJson(data string) (GetNamespaceStatusRequest, error) {
	req := GetNamespaceStatusRequest{}
	err := json.Unmarshal([]byte(data), &req)
	if err != nil {
		return GetNamespaceStatusRequest{}, err
	}
	return req, nil
}

func NewGetNamespaceStatusRequestFromDict(data map[string]interface{}) GetNamespaceStatusRequest {
	return GetNamespaceStatusRequest{
		NamespaceName: func() *string {
			v, ok := data["namespaceName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["namespaceName"])
		}(),
	}
}

func (p GetNamespaceStatusRequest) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"namespaceName": p.NamespaceName,
	}
}

func (p GetNamespaceStatusRequest) Pointer() *GetNamespaceStatusRequest {
	return &p
}

type GetNamespaceRequest struct {
	ContextStack  *string `json:"contextStack"`
	NamespaceName *string `json:"namespaceName"`
	DryRun        *bool   `json:"dryRun"`
}

func (p *GetNamespaceRequest) UnmarshalJSON(data []byte) error {
	str := string(data)
	if len(str) == 0 {
		*p = GetNamespaceRequest{}
		return nil
	}
	if str[0] == '"' {
		var strVal string
		err := json.Unmarshal(data, &strVal)
		if err != nil {
			return err
		}
		str = strVal
	}
	if str == "null" {
		*p = GetNamespaceRequest{}
	} else {
		*p = GetNamespaceRequest{}
		d := map[string]*json.RawMessage{}
		if err := json.Unmarshal([]byte(str), &d); err != nil {
			return err
		}
		if v, ok := d["namespaceName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.NamespaceName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.NamespaceName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.NamespaceName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.NamespaceName)
				}
			}
		}
	}
	return nil
}

func NewGetNamespaceRequestFromJson(data string) (GetNamespaceRequest, error) {
	req := GetNamespaceRequest{}
	err := json.Unmarshal([]byte(data), &req)
	if err != nil {
		return GetNamespaceRequest{}, err
	}
	return req, nil
}

func NewGetNamespaceRequestFromDict(data map[string]interface{}) GetNamespaceRequest {
	return GetNamespaceRequest{
		NamespaceName: func() *string {
			v, ok := data["namespaceName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["namespaceName"])
		}(),
	}
}

func (p GetNamespaceRequest) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"namespaceName": p.NamespaceName,
	}
}

func (p GetNamespaceRequest) Pointer() *GetNamespaceRequest {
	return &p
}

type UpdateNamespaceRequest struct {
	ContextStack         *string `json:"contextStack"`
	NamespaceName        *string `json:"namespaceName"`
	Description          *string `json:"description"`
	Type                 *string `json:"type"`
	GcpCredentialJson    *string `json:"gcpCredentialJson"`
	BigQueryDatasetName  *string `json:"bigQueryDatasetName"`
	LogExpireDays        *int32  `json:"logExpireDays"`
	AwsRegion            *string `json:"awsRegion"`
	AwsAccessKeyId       *string `json:"awsAccessKeyId"`
	AwsSecretAccessKey   *string `json:"awsSecretAccessKey"`
	FirehoseStreamName   *string `json:"firehoseStreamName"`
	FirehoseCompressData *string `json:"firehoseCompressData"`
	DryRun               *bool   `json:"dryRun"`
}

func (p *UpdateNamespaceRequest) UnmarshalJSON(data []byte) error {
	str := string(data)
	if len(str) == 0 {
		*p = UpdateNamespaceRequest{}
		return nil
	}
	if str[0] == '"' {
		var strVal string
		err := json.Unmarshal(data, &strVal)
		if err != nil {
			return err
		}
		str = strVal
	}
	if str == "null" {
		*p = UpdateNamespaceRequest{}
	} else {
		*p = UpdateNamespaceRequest{}
		d := map[string]*json.RawMessage{}
		if err := json.Unmarshal([]byte(str), &d); err != nil {
			return err
		}
		if v, ok := d["namespaceName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.NamespaceName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.NamespaceName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.NamespaceName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.NamespaceName)
				}
			}
		}
		if v, ok := d["description"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.Description = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.Description = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.Description = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.Description = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.Description = &strValue
				default:
					_ = json.Unmarshal(*v, &p.Description)
				}
			}
		}
		if v, ok := d["type"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.Type = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.Type = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.Type = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.Type = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.Type = &strValue
				default:
					_ = json.Unmarshal(*v, &p.Type)
				}
			}
		}
		if v, ok := d["gcpCredentialJson"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.GcpCredentialJson = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.GcpCredentialJson = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.GcpCredentialJson = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.GcpCredentialJson = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.GcpCredentialJson = &strValue
				default:
					_ = json.Unmarshal(*v, &p.GcpCredentialJson)
				}
			}
		}
		if v, ok := d["bigQueryDatasetName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.BigQueryDatasetName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.BigQueryDatasetName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.BigQueryDatasetName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.BigQueryDatasetName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.BigQueryDatasetName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.BigQueryDatasetName)
				}
			}
		}
		if v, ok := d["logExpireDays"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.LogExpireDays)
		}
		if v, ok := d["awsRegion"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.AwsRegion = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.AwsRegion = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.AwsRegion = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.AwsRegion = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.AwsRegion = &strValue
				default:
					_ = json.Unmarshal(*v, &p.AwsRegion)
				}
			}
		}
		if v, ok := d["awsAccessKeyId"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.AwsAccessKeyId = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.AwsAccessKeyId = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.AwsAccessKeyId = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.AwsAccessKeyId = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.AwsAccessKeyId = &strValue
				default:
					_ = json.Unmarshal(*v, &p.AwsAccessKeyId)
				}
			}
		}
		if v, ok := d["awsSecretAccessKey"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.AwsSecretAccessKey = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.AwsSecretAccessKey = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.AwsSecretAccessKey = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.AwsSecretAccessKey = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.AwsSecretAccessKey = &strValue
				default:
					_ = json.Unmarshal(*v, &p.AwsSecretAccessKey)
				}
			}
		}
		if v, ok := d["firehoseStreamName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.FirehoseStreamName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.FirehoseStreamName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.FirehoseStreamName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.FirehoseStreamName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.FirehoseStreamName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.FirehoseStreamName)
				}
			}
		}
		if v, ok := d["firehoseCompressData"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.FirehoseCompressData = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.FirehoseCompressData = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.FirehoseCompressData = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.FirehoseCompressData = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.FirehoseCompressData = &strValue
				default:
					_ = json.Unmarshal(*v, &p.FirehoseCompressData)
				}
			}
		}
	}
	return nil
}

func NewUpdateNamespaceRequestFromJson(data string) (UpdateNamespaceRequest, error) {
	req := UpdateNamespaceRequest{}
	err := json.Unmarshal([]byte(data), &req)
	if err != nil {
		return UpdateNamespaceRequest{}, err
	}
	return req, nil
}

func NewUpdateNamespaceRequestFromDict(data map[string]interface{}) UpdateNamespaceRequest {
	return UpdateNamespaceRequest{
		NamespaceName: func() *string {
			v, ok := data["namespaceName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["namespaceName"])
		}(),
		Description: func() *string {
			v, ok := data["description"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["description"])
		}(),
		Type: func() *string {
			v, ok := data["type"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["type"])
		}(),
		GcpCredentialJson: func() *string {
			v, ok := data["gcpCredentialJson"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["gcpCredentialJson"])
		}(),
		BigQueryDatasetName: func() *string {
			v, ok := data["bigQueryDatasetName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["bigQueryDatasetName"])
		}(),
		LogExpireDays: func() *int32 {
			v, ok := data["logExpireDays"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt32(data["logExpireDays"])
		}(),
		AwsRegion: func() *string {
			v, ok := data["awsRegion"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["awsRegion"])
		}(),
		AwsAccessKeyId: func() *string {
			v, ok := data["awsAccessKeyId"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["awsAccessKeyId"])
		}(),
		AwsSecretAccessKey: func() *string {
			v, ok := data["awsSecretAccessKey"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["awsSecretAccessKey"])
		}(),
		FirehoseStreamName: func() *string {
			v, ok := data["firehoseStreamName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["firehoseStreamName"])
		}(),
		FirehoseCompressData: func() *string {
			v, ok := data["firehoseCompressData"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["firehoseCompressData"])
		}(),
	}
}

func (p UpdateNamespaceRequest) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"namespaceName":        p.NamespaceName,
		"description":          p.Description,
		"type":                 p.Type,
		"gcpCredentialJson":    p.GcpCredentialJson,
		"bigQueryDatasetName":  p.BigQueryDatasetName,
		"logExpireDays":        p.LogExpireDays,
		"awsRegion":            p.AwsRegion,
		"awsAccessKeyId":       p.AwsAccessKeyId,
		"awsSecretAccessKey":   p.AwsSecretAccessKey,
		"firehoseStreamName":   p.FirehoseStreamName,
		"firehoseCompressData": p.FirehoseCompressData,
	}
}

func (p UpdateNamespaceRequest) Pointer() *UpdateNamespaceRequest {
	return &p
}

type DeleteNamespaceRequest struct {
	ContextStack  *string `json:"contextStack"`
	NamespaceName *string `json:"namespaceName"`
	DryRun        *bool   `json:"dryRun"`
}

func (p *DeleteNamespaceRequest) UnmarshalJSON(data []byte) error {
	str := string(data)
	if len(str) == 0 {
		*p = DeleteNamespaceRequest{}
		return nil
	}
	if str[0] == '"' {
		var strVal string
		err := json.Unmarshal(data, &strVal)
		if err != nil {
			return err
		}
		str = strVal
	}
	if str == "null" {
		*p = DeleteNamespaceRequest{}
	} else {
		*p = DeleteNamespaceRequest{}
		d := map[string]*json.RawMessage{}
		if err := json.Unmarshal([]byte(str), &d); err != nil {
			return err
		}
		if v, ok := d["namespaceName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.NamespaceName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.NamespaceName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.NamespaceName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.NamespaceName)
				}
			}
		}
	}
	return nil
}

func NewDeleteNamespaceRequestFromJson(data string) (DeleteNamespaceRequest, error) {
	req := DeleteNamespaceRequest{}
	err := json.Unmarshal([]byte(data), &req)
	if err != nil {
		return DeleteNamespaceRequest{}, err
	}
	return req, nil
}

func NewDeleteNamespaceRequestFromDict(data map[string]interface{}) DeleteNamespaceRequest {
	return DeleteNamespaceRequest{
		NamespaceName: func() *string {
			v, ok := data["namespaceName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["namespaceName"])
		}(),
	}
}

func (p DeleteNamespaceRequest) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"namespaceName": p.NamespaceName,
	}
}

func (p DeleteNamespaceRequest) Pointer() *DeleteNamespaceRequest {
	return &p
}

type GetServiceVersionRequest struct {
	ContextStack *string `json:"contextStack"`
	DryRun       *bool   `json:"dryRun"`
}

func (p *GetServiceVersionRequest) UnmarshalJSON(data []byte) error {
	str := string(data)
	if len(str) == 0 {
		*p = GetServiceVersionRequest{}
		return nil
	}
	if str[0] == '"' {
		var strVal string
		err := json.Unmarshal(data, &strVal)
		if err != nil {
			return err
		}
		str = strVal
	}
	if str == "null" {
		*p = GetServiceVersionRequest{}
	} else {
		*p = GetServiceVersionRequest{}
		d := map[string]*json.RawMessage{}
		if err := json.Unmarshal([]byte(str), &d); err != nil {
			return err
		}
	}
	return nil
}

func NewGetServiceVersionRequestFromJson(data string) (GetServiceVersionRequest, error) {
	req := GetServiceVersionRequest{}
	err := json.Unmarshal([]byte(data), &req)
	if err != nil {
		return GetServiceVersionRequest{}, err
	}
	return req, nil
}

func NewGetServiceVersionRequestFromDict(data map[string]interface{}) GetServiceVersionRequest {
	return GetServiceVersionRequest{}
}

func (p GetServiceVersionRequest) ToDict() map[string]interface{} {
	return map[string]interface{}{}
}

func (p GetServiceVersionRequest) Pointer() *GetServiceVersionRequest {
	return &p
}

type QueryAccessLogRequest struct {
	ContextStack    *string `json:"contextStack"`
	NamespaceName   *string `json:"namespaceName"`
	Service         *string `json:"service"`
	Method          *string `json:"method"`
	UserId          *string `json:"userId"`
	Begin           *int64  `json:"begin"`
	End             *int64  `json:"end"`
	LongTerm        *bool   `json:"longTerm"`
	PageToken       *string `json:"pageToken"`
	Limit           *int32  `json:"limit"`
	TimeOffsetToken *string `json:"timeOffsetToken"`
	DryRun          *bool   `json:"dryRun"`
}

func (p *QueryAccessLogRequest) UnmarshalJSON(data []byte) error {
	str := string(data)
	if len(str) == 0 {
		*p = QueryAccessLogRequest{}
		return nil
	}
	if str[0] == '"' {
		var strVal string
		err := json.Unmarshal(data, &strVal)
		if err != nil {
			return err
		}
		str = strVal
	}
	if str == "null" {
		*p = QueryAccessLogRequest{}
	} else {
		*p = QueryAccessLogRequest{}
		d := map[string]*json.RawMessage{}
		if err := json.Unmarshal([]byte(str), &d); err != nil {
			return err
		}
		if v, ok := d["namespaceName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.NamespaceName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.NamespaceName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.NamespaceName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.NamespaceName)
				}
			}
		}
		if v, ok := d["service"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.Service = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.Service = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.Service = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.Service = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.Service = &strValue
				default:
					_ = json.Unmarshal(*v, &p.Service)
				}
			}
		}
		if v, ok := d["method"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.Method = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.Method = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.Method = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.Method = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.Method = &strValue
				default:
					_ = json.Unmarshal(*v, &p.Method)
				}
			}
		}
		if v, ok := d["userId"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.UserId = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.UserId = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.UserId = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.UserId = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.UserId = &strValue
				default:
					_ = json.Unmarshal(*v, &p.UserId)
				}
			}
		}
		if v, ok := d["begin"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Begin)
		}
		if v, ok := d["end"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.End)
		}
		if v, ok := d["longTerm"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.LongTerm)
		}
		if v, ok := d["pageToken"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.PageToken = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.PageToken = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.PageToken = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.PageToken = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.PageToken = &strValue
				default:
					_ = json.Unmarshal(*v, &p.PageToken)
				}
			}
		}
		if v, ok := d["limit"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Limit)
		}
		if v, ok := d["timeOffsetToken"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.TimeOffsetToken = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.TimeOffsetToken = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.TimeOffsetToken = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.TimeOffsetToken = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.TimeOffsetToken = &strValue
				default:
					_ = json.Unmarshal(*v, &p.TimeOffsetToken)
				}
			}
		}
	}
	return nil
}

func NewQueryAccessLogRequestFromJson(data string) (QueryAccessLogRequest, error) {
	req := QueryAccessLogRequest{}
	err := json.Unmarshal([]byte(data), &req)
	if err != nil {
		return QueryAccessLogRequest{}, err
	}
	return req, nil
}

func NewQueryAccessLogRequestFromDict(data map[string]interface{}) QueryAccessLogRequest {
	return QueryAccessLogRequest{
		NamespaceName: func() *string {
			v, ok := data["namespaceName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["namespaceName"])
		}(),
		Service: func() *string {
			v, ok := data["service"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["service"])
		}(),
		Method: func() *string {
			v, ok := data["method"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["method"])
		}(),
		UserId: func() *string {
			v, ok := data["userId"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["userId"])
		}(),
		Begin: func() *int64 {
			v, ok := data["begin"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["begin"])
		}(),
		End: func() *int64 {
			v, ok := data["end"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["end"])
		}(),
		LongTerm: func() *bool {
			v, ok := data["longTerm"]
			if !ok || v == nil {
				return nil
			}
			return core.CastBool(data["longTerm"])
		}(),
		PageToken: func() *string {
			v, ok := data["pageToken"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["pageToken"])
		}(),
		Limit: func() *int32 {
			v, ok := data["limit"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt32(data["limit"])
		}(),
		TimeOffsetToken: func() *string {
			v, ok := data["timeOffsetToken"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["timeOffsetToken"])
		}(),
	}
}

func (p QueryAccessLogRequest) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"namespaceName":   p.NamespaceName,
		"service":         p.Service,
		"method":          p.Method,
		"userId":          p.UserId,
		"begin":           p.Begin,
		"end":             p.End,
		"longTerm":        p.LongTerm,
		"pageToken":       p.PageToken,
		"limit":           p.Limit,
		"timeOffsetToken": p.TimeOffsetToken,
	}
}

func (p QueryAccessLogRequest) Pointer() *QueryAccessLogRequest {
	return &p
}

type CountAccessLogRequest struct {
	ContextStack    *string `json:"contextStack"`
	NamespaceName   *string `json:"namespaceName"`
	Service         *bool   `json:"service"`
	Method          *bool   `json:"method"`
	UserId          *bool   `json:"userId"`
	Begin           *int64  `json:"begin"`
	End             *int64  `json:"end"`
	LongTerm        *bool   `json:"longTerm"`
	PageToken       *string `json:"pageToken"`
	Limit           *int32  `json:"limit"`
	TimeOffsetToken *string `json:"timeOffsetToken"`
	DryRun          *bool   `json:"dryRun"`
}

func (p *CountAccessLogRequest) UnmarshalJSON(data []byte) error {
	str := string(data)
	if len(str) == 0 {
		*p = CountAccessLogRequest{}
		return nil
	}
	if str[0] == '"' {
		var strVal string
		err := json.Unmarshal(data, &strVal)
		if err != nil {
			return err
		}
		str = strVal
	}
	if str == "null" {
		*p = CountAccessLogRequest{}
	} else {
		*p = CountAccessLogRequest{}
		d := map[string]*json.RawMessage{}
		if err := json.Unmarshal([]byte(str), &d); err != nil {
			return err
		}
		if v, ok := d["namespaceName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.NamespaceName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.NamespaceName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.NamespaceName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.NamespaceName)
				}
			}
		}
		if v, ok := d["service"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Service)
		}
		if v, ok := d["method"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Method)
		}
		if v, ok := d["userId"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.UserId)
		}
		if v, ok := d["begin"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Begin)
		}
		if v, ok := d["end"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.End)
		}
		if v, ok := d["longTerm"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.LongTerm)
		}
		if v, ok := d["pageToken"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.PageToken = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.PageToken = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.PageToken = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.PageToken = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.PageToken = &strValue
				default:
					_ = json.Unmarshal(*v, &p.PageToken)
				}
			}
		}
		if v, ok := d["limit"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Limit)
		}
		if v, ok := d["timeOffsetToken"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.TimeOffsetToken = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.TimeOffsetToken = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.TimeOffsetToken = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.TimeOffsetToken = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.TimeOffsetToken = &strValue
				default:
					_ = json.Unmarshal(*v, &p.TimeOffsetToken)
				}
			}
		}
	}
	return nil
}

func NewCountAccessLogRequestFromJson(data string) (CountAccessLogRequest, error) {
	req := CountAccessLogRequest{}
	err := json.Unmarshal([]byte(data), &req)
	if err != nil {
		return CountAccessLogRequest{}, err
	}
	return req, nil
}

func NewCountAccessLogRequestFromDict(data map[string]interface{}) CountAccessLogRequest {
	return CountAccessLogRequest{
		NamespaceName: func() *string {
			v, ok := data["namespaceName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["namespaceName"])
		}(),
		Service: func() *bool {
			v, ok := data["service"]
			if !ok || v == nil {
				return nil
			}
			return core.CastBool(data["service"])
		}(),
		Method: func() *bool {
			v, ok := data["method"]
			if !ok || v == nil {
				return nil
			}
			return core.CastBool(data["method"])
		}(),
		UserId: func() *bool {
			v, ok := data["userId"]
			if !ok || v == nil {
				return nil
			}
			return core.CastBool(data["userId"])
		}(),
		Begin: func() *int64 {
			v, ok := data["begin"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["begin"])
		}(),
		End: func() *int64 {
			v, ok := data["end"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["end"])
		}(),
		LongTerm: func() *bool {
			v, ok := data["longTerm"]
			if !ok || v == nil {
				return nil
			}
			return core.CastBool(data["longTerm"])
		}(),
		PageToken: func() *string {
			v, ok := data["pageToken"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["pageToken"])
		}(),
		Limit: func() *int32 {
			v, ok := data["limit"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt32(data["limit"])
		}(),
		TimeOffsetToken: func() *string {
			v, ok := data["timeOffsetToken"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["timeOffsetToken"])
		}(),
	}
}

func (p CountAccessLogRequest) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"namespaceName":   p.NamespaceName,
		"service":         p.Service,
		"method":          p.Method,
		"userId":          p.UserId,
		"begin":           p.Begin,
		"end":             p.End,
		"longTerm":        p.LongTerm,
		"pageToken":       p.PageToken,
		"limit":           p.Limit,
		"timeOffsetToken": p.TimeOffsetToken,
	}
}

func (p CountAccessLogRequest) Pointer() *CountAccessLogRequest {
	return &p
}

type QueryIssueStampSheetLogRequest struct {
	ContextStack    *string `json:"contextStack"`
	NamespaceName   *string `json:"namespaceName"`
	Service         *string `json:"service"`
	Method          *string `json:"method"`
	UserId          *string `json:"userId"`
	Action          *string `json:"action"`
	Begin           *int64  `json:"begin"`
	End             *int64  `json:"end"`
	LongTerm        *bool   `json:"longTerm"`
	PageToken       *string `json:"pageToken"`
	Limit           *int32  `json:"limit"`
	TimeOffsetToken *string `json:"timeOffsetToken"`
	DryRun          *bool   `json:"dryRun"`
}

func (p *QueryIssueStampSheetLogRequest) UnmarshalJSON(data []byte) error {
	str := string(data)
	if len(str) == 0 {
		*p = QueryIssueStampSheetLogRequest{}
		return nil
	}
	if str[0] == '"' {
		var strVal string
		err := json.Unmarshal(data, &strVal)
		if err != nil {
			return err
		}
		str = strVal
	}
	if str == "null" {
		*p = QueryIssueStampSheetLogRequest{}
	} else {
		*p = QueryIssueStampSheetLogRequest{}
		d := map[string]*json.RawMessage{}
		if err := json.Unmarshal([]byte(str), &d); err != nil {
			return err
		}
		if v, ok := d["namespaceName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.NamespaceName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.NamespaceName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.NamespaceName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.NamespaceName)
				}
			}
		}
		if v, ok := d["service"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.Service = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.Service = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.Service = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.Service = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.Service = &strValue
				default:
					_ = json.Unmarshal(*v, &p.Service)
				}
			}
		}
		if v, ok := d["method"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.Method = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.Method = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.Method = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.Method = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.Method = &strValue
				default:
					_ = json.Unmarshal(*v, &p.Method)
				}
			}
		}
		if v, ok := d["userId"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.UserId = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.UserId = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.UserId = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.UserId = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.UserId = &strValue
				default:
					_ = json.Unmarshal(*v, &p.UserId)
				}
			}
		}
		if v, ok := d["action"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.Action = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.Action = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.Action = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.Action = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.Action = &strValue
				default:
					_ = json.Unmarshal(*v, &p.Action)
				}
			}
		}
		if v, ok := d["begin"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Begin)
		}
		if v, ok := d["end"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.End)
		}
		if v, ok := d["longTerm"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.LongTerm)
		}
		if v, ok := d["pageToken"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.PageToken = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.PageToken = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.PageToken = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.PageToken = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.PageToken = &strValue
				default:
					_ = json.Unmarshal(*v, &p.PageToken)
				}
			}
		}
		if v, ok := d["limit"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Limit)
		}
		if v, ok := d["timeOffsetToken"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.TimeOffsetToken = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.TimeOffsetToken = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.TimeOffsetToken = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.TimeOffsetToken = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.TimeOffsetToken = &strValue
				default:
					_ = json.Unmarshal(*v, &p.TimeOffsetToken)
				}
			}
		}
	}
	return nil
}

func NewQueryIssueStampSheetLogRequestFromJson(data string) (QueryIssueStampSheetLogRequest, error) {
	req := QueryIssueStampSheetLogRequest{}
	err := json.Unmarshal([]byte(data), &req)
	if err != nil {
		return QueryIssueStampSheetLogRequest{}, err
	}
	return req, nil
}

func NewQueryIssueStampSheetLogRequestFromDict(data map[string]interface{}) QueryIssueStampSheetLogRequest {
	return QueryIssueStampSheetLogRequest{
		NamespaceName: func() *string {
			v, ok := data["namespaceName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["namespaceName"])
		}(),
		Service: func() *string {
			v, ok := data["service"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["service"])
		}(),
		Method: func() *string {
			v, ok := data["method"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["method"])
		}(),
		UserId: func() *string {
			v, ok := data["userId"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["userId"])
		}(),
		Action: func() *string {
			v, ok := data["action"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["action"])
		}(),
		Begin: func() *int64 {
			v, ok := data["begin"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["begin"])
		}(),
		End: func() *int64 {
			v, ok := data["end"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["end"])
		}(),
		LongTerm: func() *bool {
			v, ok := data["longTerm"]
			if !ok || v == nil {
				return nil
			}
			return core.CastBool(data["longTerm"])
		}(),
		PageToken: func() *string {
			v, ok := data["pageToken"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["pageToken"])
		}(),
		Limit: func() *int32 {
			v, ok := data["limit"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt32(data["limit"])
		}(),
		TimeOffsetToken: func() *string {
			v, ok := data["timeOffsetToken"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["timeOffsetToken"])
		}(),
	}
}

func (p QueryIssueStampSheetLogRequest) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"namespaceName":   p.NamespaceName,
		"service":         p.Service,
		"method":          p.Method,
		"userId":          p.UserId,
		"action":          p.Action,
		"begin":           p.Begin,
		"end":             p.End,
		"longTerm":        p.LongTerm,
		"pageToken":       p.PageToken,
		"limit":           p.Limit,
		"timeOffsetToken": p.TimeOffsetToken,
	}
}

func (p QueryIssueStampSheetLogRequest) Pointer() *QueryIssueStampSheetLogRequest {
	return &p
}

type CountIssueStampSheetLogRequest struct {
	ContextStack    *string `json:"contextStack"`
	NamespaceName   *string `json:"namespaceName"`
	Service         *bool   `json:"service"`
	Method          *bool   `json:"method"`
	UserId          *bool   `json:"userId"`
	Action          *bool   `json:"action"`
	Begin           *int64  `json:"begin"`
	End             *int64  `json:"end"`
	LongTerm        *bool   `json:"longTerm"`
	PageToken       *string `json:"pageToken"`
	Limit           *int32  `json:"limit"`
	TimeOffsetToken *string `json:"timeOffsetToken"`
	DryRun          *bool   `json:"dryRun"`
}

func (p *CountIssueStampSheetLogRequest) UnmarshalJSON(data []byte) error {
	str := string(data)
	if len(str) == 0 {
		*p = CountIssueStampSheetLogRequest{}
		return nil
	}
	if str[0] == '"' {
		var strVal string
		err := json.Unmarshal(data, &strVal)
		if err != nil {
			return err
		}
		str = strVal
	}
	if str == "null" {
		*p = CountIssueStampSheetLogRequest{}
	} else {
		*p = CountIssueStampSheetLogRequest{}
		d := map[string]*json.RawMessage{}
		if err := json.Unmarshal([]byte(str), &d); err != nil {
			return err
		}
		if v, ok := d["namespaceName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.NamespaceName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.NamespaceName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.NamespaceName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.NamespaceName)
				}
			}
		}
		if v, ok := d["service"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Service)
		}
		if v, ok := d["method"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Method)
		}
		if v, ok := d["userId"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.UserId)
		}
		if v, ok := d["action"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Action)
		}
		if v, ok := d["begin"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Begin)
		}
		if v, ok := d["end"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.End)
		}
		if v, ok := d["longTerm"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.LongTerm)
		}
		if v, ok := d["pageToken"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.PageToken = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.PageToken = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.PageToken = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.PageToken = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.PageToken = &strValue
				default:
					_ = json.Unmarshal(*v, &p.PageToken)
				}
			}
		}
		if v, ok := d["limit"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Limit)
		}
		if v, ok := d["timeOffsetToken"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.TimeOffsetToken = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.TimeOffsetToken = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.TimeOffsetToken = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.TimeOffsetToken = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.TimeOffsetToken = &strValue
				default:
					_ = json.Unmarshal(*v, &p.TimeOffsetToken)
				}
			}
		}
	}
	return nil
}

func NewCountIssueStampSheetLogRequestFromJson(data string) (CountIssueStampSheetLogRequest, error) {
	req := CountIssueStampSheetLogRequest{}
	err := json.Unmarshal([]byte(data), &req)
	if err != nil {
		return CountIssueStampSheetLogRequest{}, err
	}
	return req, nil
}

func NewCountIssueStampSheetLogRequestFromDict(data map[string]interface{}) CountIssueStampSheetLogRequest {
	return CountIssueStampSheetLogRequest{
		NamespaceName: func() *string {
			v, ok := data["namespaceName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["namespaceName"])
		}(),
		Service: func() *bool {
			v, ok := data["service"]
			if !ok || v == nil {
				return nil
			}
			return core.CastBool(data["service"])
		}(),
		Method: func() *bool {
			v, ok := data["method"]
			if !ok || v == nil {
				return nil
			}
			return core.CastBool(data["method"])
		}(),
		UserId: func() *bool {
			v, ok := data["userId"]
			if !ok || v == nil {
				return nil
			}
			return core.CastBool(data["userId"])
		}(),
		Action: func() *bool {
			v, ok := data["action"]
			if !ok || v == nil {
				return nil
			}
			return core.CastBool(data["action"])
		}(),
		Begin: func() *int64 {
			v, ok := data["begin"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["begin"])
		}(),
		End: func() *int64 {
			v, ok := data["end"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["end"])
		}(),
		LongTerm: func() *bool {
			v, ok := data["longTerm"]
			if !ok || v == nil {
				return nil
			}
			return core.CastBool(data["longTerm"])
		}(),
		PageToken: func() *string {
			v, ok := data["pageToken"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["pageToken"])
		}(),
		Limit: func() *int32 {
			v, ok := data["limit"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt32(data["limit"])
		}(),
		TimeOffsetToken: func() *string {
			v, ok := data["timeOffsetToken"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["timeOffsetToken"])
		}(),
	}
}

func (p CountIssueStampSheetLogRequest) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"namespaceName":   p.NamespaceName,
		"service":         p.Service,
		"method":          p.Method,
		"userId":          p.UserId,
		"action":          p.Action,
		"begin":           p.Begin,
		"end":             p.End,
		"longTerm":        p.LongTerm,
		"pageToken":       p.PageToken,
		"limit":           p.Limit,
		"timeOffsetToken": p.TimeOffsetToken,
	}
}

func (p CountIssueStampSheetLogRequest) Pointer() *CountIssueStampSheetLogRequest {
	return &p
}

type QueryExecuteStampSheetLogRequest struct {
	ContextStack    *string `json:"contextStack"`
	NamespaceName   *string `json:"namespaceName"`
	Service         *string `json:"service"`
	Method          *string `json:"method"`
	UserId          *string `json:"userId"`
	Action          *string `json:"action"`
	Begin           *int64  `json:"begin"`
	End             *int64  `json:"end"`
	LongTerm        *bool   `json:"longTerm"`
	PageToken       *string `json:"pageToken"`
	Limit           *int32  `json:"limit"`
	TimeOffsetToken *string `json:"timeOffsetToken"`
	DryRun          *bool   `json:"dryRun"`
}

func (p *QueryExecuteStampSheetLogRequest) UnmarshalJSON(data []byte) error {
	str := string(data)
	if len(str) == 0 {
		*p = QueryExecuteStampSheetLogRequest{}
		return nil
	}
	if str[0] == '"' {
		var strVal string
		err := json.Unmarshal(data, &strVal)
		if err != nil {
			return err
		}
		str = strVal
	}
	if str == "null" {
		*p = QueryExecuteStampSheetLogRequest{}
	} else {
		*p = QueryExecuteStampSheetLogRequest{}
		d := map[string]*json.RawMessage{}
		if err := json.Unmarshal([]byte(str), &d); err != nil {
			return err
		}
		if v, ok := d["namespaceName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.NamespaceName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.NamespaceName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.NamespaceName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.NamespaceName)
				}
			}
		}
		if v, ok := d["service"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.Service = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.Service = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.Service = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.Service = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.Service = &strValue
				default:
					_ = json.Unmarshal(*v, &p.Service)
				}
			}
		}
		if v, ok := d["method"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.Method = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.Method = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.Method = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.Method = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.Method = &strValue
				default:
					_ = json.Unmarshal(*v, &p.Method)
				}
			}
		}
		if v, ok := d["userId"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.UserId = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.UserId = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.UserId = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.UserId = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.UserId = &strValue
				default:
					_ = json.Unmarshal(*v, &p.UserId)
				}
			}
		}
		if v, ok := d["action"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.Action = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.Action = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.Action = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.Action = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.Action = &strValue
				default:
					_ = json.Unmarshal(*v, &p.Action)
				}
			}
		}
		if v, ok := d["begin"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Begin)
		}
		if v, ok := d["end"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.End)
		}
		if v, ok := d["longTerm"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.LongTerm)
		}
		if v, ok := d["pageToken"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.PageToken = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.PageToken = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.PageToken = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.PageToken = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.PageToken = &strValue
				default:
					_ = json.Unmarshal(*v, &p.PageToken)
				}
			}
		}
		if v, ok := d["limit"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Limit)
		}
		if v, ok := d["timeOffsetToken"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.TimeOffsetToken = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.TimeOffsetToken = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.TimeOffsetToken = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.TimeOffsetToken = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.TimeOffsetToken = &strValue
				default:
					_ = json.Unmarshal(*v, &p.TimeOffsetToken)
				}
			}
		}
	}
	return nil
}

func NewQueryExecuteStampSheetLogRequestFromJson(data string) (QueryExecuteStampSheetLogRequest, error) {
	req := QueryExecuteStampSheetLogRequest{}
	err := json.Unmarshal([]byte(data), &req)
	if err != nil {
		return QueryExecuteStampSheetLogRequest{}, err
	}
	return req, nil
}

func NewQueryExecuteStampSheetLogRequestFromDict(data map[string]interface{}) QueryExecuteStampSheetLogRequest {
	return QueryExecuteStampSheetLogRequest{
		NamespaceName: func() *string {
			v, ok := data["namespaceName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["namespaceName"])
		}(),
		Service: func() *string {
			v, ok := data["service"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["service"])
		}(),
		Method: func() *string {
			v, ok := data["method"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["method"])
		}(),
		UserId: func() *string {
			v, ok := data["userId"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["userId"])
		}(),
		Action: func() *string {
			v, ok := data["action"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["action"])
		}(),
		Begin: func() *int64 {
			v, ok := data["begin"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["begin"])
		}(),
		End: func() *int64 {
			v, ok := data["end"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["end"])
		}(),
		LongTerm: func() *bool {
			v, ok := data["longTerm"]
			if !ok || v == nil {
				return nil
			}
			return core.CastBool(data["longTerm"])
		}(),
		PageToken: func() *string {
			v, ok := data["pageToken"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["pageToken"])
		}(),
		Limit: func() *int32 {
			v, ok := data["limit"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt32(data["limit"])
		}(),
		TimeOffsetToken: func() *string {
			v, ok := data["timeOffsetToken"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["timeOffsetToken"])
		}(),
	}
}

func (p QueryExecuteStampSheetLogRequest) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"namespaceName":   p.NamespaceName,
		"service":         p.Service,
		"method":          p.Method,
		"userId":          p.UserId,
		"action":          p.Action,
		"begin":           p.Begin,
		"end":             p.End,
		"longTerm":        p.LongTerm,
		"pageToken":       p.PageToken,
		"limit":           p.Limit,
		"timeOffsetToken": p.TimeOffsetToken,
	}
}

func (p QueryExecuteStampSheetLogRequest) Pointer() *QueryExecuteStampSheetLogRequest {
	return &p
}

type CountExecuteStampSheetLogRequest struct {
	ContextStack    *string `json:"contextStack"`
	NamespaceName   *string `json:"namespaceName"`
	Service         *bool   `json:"service"`
	Method          *bool   `json:"method"`
	UserId          *bool   `json:"userId"`
	Action          *bool   `json:"action"`
	Begin           *int64  `json:"begin"`
	End             *int64  `json:"end"`
	LongTerm        *bool   `json:"longTerm"`
	PageToken       *string `json:"pageToken"`
	Limit           *int32  `json:"limit"`
	TimeOffsetToken *string `json:"timeOffsetToken"`
	DryRun          *bool   `json:"dryRun"`
}

func (p *CountExecuteStampSheetLogRequest) UnmarshalJSON(data []byte) error {
	str := string(data)
	if len(str) == 0 {
		*p = CountExecuteStampSheetLogRequest{}
		return nil
	}
	if str[0] == '"' {
		var strVal string
		err := json.Unmarshal(data, &strVal)
		if err != nil {
			return err
		}
		str = strVal
	}
	if str == "null" {
		*p = CountExecuteStampSheetLogRequest{}
	} else {
		*p = CountExecuteStampSheetLogRequest{}
		d := map[string]*json.RawMessage{}
		if err := json.Unmarshal([]byte(str), &d); err != nil {
			return err
		}
		if v, ok := d["namespaceName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.NamespaceName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.NamespaceName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.NamespaceName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.NamespaceName)
				}
			}
		}
		if v, ok := d["service"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Service)
		}
		if v, ok := d["method"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Method)
		}
		if v, ok := d["userId"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.UserId)
		}
		if v, ok := d["action"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Action)
		}
		if v, ok := d["begin"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Begin)
		}
		if v, ok := d["end"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.End)
		}
		if v, ok := d["longTerm"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.LongTerm)
		}
		if v, ok := d["pageToken"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.PageToken = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.PageToken = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.PageToken = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.PageToken = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.PageToken = &strValue
				default:
					_ = json.Unmarshal(*v, &p.PageToken)
				}
			}
		}
		if v, ok := d["limit"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Limit)
		}
		if v, ok := d["timeOffsetToken"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.TimeOffsetToken = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.TimeOffsetToken = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.TimeOffsetToken = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.TimeOffsetToken = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.TimeOffsetToken = &strValue
				default:
					_ = json.Unmarshal(*v, &p.TimeOffsetToken)
				}
			}
		}
	}
	return nil
}

func NewCountExecuteStampSheetLogRequestFromJson(data string) (CountExecuteStampSheetLogRequest, error) {
	req := CountExecuteStampSheetLogRequest{}
	err := json.Unmarshal([]byte(data), &req)
	if err != nil {
		return CountExecuteStampSheetLogRequest{}, err
	}
	return req, nil
}

func NewCountExecuteStampSheetLogRequestFromDict(data map[string]interface{}) CountExecuteStampSheetLogRequest {
	return CountExecuteStampSheetLogRequest{
		NamespaceName: func() *string {
			v, ok := data["namespaceName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["namespaceName"])
		}(),
		Service: func() *bool {
			v, ok := data["service"]
			if !ok || v == nil {
				return nil
			}
			return core.CastBool(data["service"])
		}(),
		Method: func() *bool {
			v, ok := data["method"]
			if !ok || v == nil {
				return nil
			}
			return core.CastBool(data["method"])
		}(),
		UserId: func() *bool {
			v, ok := data["userId"]
			if !ok || v == nil {
				return nil
			}
			return core.CastBool(data["userId"])
		}(),
		Action: func() *bool {
			v, ok := data["action"]
			if !ok || v == nil {
				return nil
			}
			return core.CastBool(data["action"])
		}(),
		Begin: func() *int64 {
			v, ok := data["begin"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["begin"])
		}(),
		End: func() *int64 {
			v, ok := data["end"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["end"])
		}(),
		LongTerm: func() *bool {
			v, ok := data["longTerm"]
			if !ok || v == nil {
				return nil
			}
			return core.CastBool(data["longTerm"])
		}(),
		PageToken: func() *string {
			v, ok := data["pageToken"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["pageToken"])
		}(),
		Limit: func() *int32 {
			v, ok := data["limit"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt32(data["limit"])
		}(),
		TimeOffsetToken: func() *string {
			v, ok := data["timeOffsetToken"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["timeOffsetToken"])
		}(),
	}
}

func (p CountExecuteStampSheetLogRequest) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"namespaceName":   p.NamespaceName,
		"service":         p.Service,
		"method":          p.Method,
		"userId":          p.UserId,
		"action":          p.Action,
		"begin":           p.Begin,
		"end":             p.End,
		"longTerm":        p.LongTerm,
		"pageToken":       p.PageToken,
		"limit":           p.Limit,
		"timeOffsetToken": p.TimeOffsetToken,
	}
}

func (p CountExecuteStampSheetLogRequest) Pointer() *CountExecuteStampSheetLogRequest {
	return &p
}

type QueryExecuteStampTaskLogRequest struct {
	ContextStack    *string `json:"contextStack"`
	NamespaceName   *string `json:"namespaceName"`
	Service         *string `json:"service"`
	Method          *string `json:"method"`
	UserId          *string `json:"userId"`
	Action          *string `json:"action"`
	Begin           *int64  `json:"begin"`
	End             *int64  `json:"end"`
	LongTerm        *bool   `json:"longTerm"`
	PageToken       *string `json:"pageToken"`
	Limit           *int32  `json:"limit"`
	TimeOffsetToken *string `json:"timeOffsetToken"`
	DryRun          *bool   `json:"dryRun"`
}

func (p *QueryExecuteStampTaskLogRequest) UnmarshalJSON(data []byte) error {
	str := string(data)
	if len(str) == 0 {
		*p = QueryExecuteStampTaskLogRequest{}
		return nil
	}
	if str[0] == '"' {
		var strVal string
		err := json.Unmarshal(data, &strVal)
		if err != nil {
			return err
		}
		str = strVal
	}
	if str == "null" {
		*p = QueryExecuteStampTaskLogRequest{}
	} else {
		*p = QueryExecuteStampTaskLogRequest{}
		d := map[string]*json.RawMessage{}
		if err := json.Unmarshal([]byte(str), &d); err != nil {
			return err
		}
		if v, ok := d["namespaceName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.NamespaceName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.NamespaceName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.NamespaceName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.NamespaceName)
				}
			}
		}
		if v, ok := d["service"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.Service = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.Service = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.Service = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.Service = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.Service = &strValue
				default:
					_ = json.Unmarshal(*v, &p.Service)
				}
			}
		}
		if v, ok := d["method"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.Method = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.Method = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.Method = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.Method = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.Method = &strValue
				default:
					_ = json.Unmarshal(*v, &p.Method)
				}
			}
		}
		if v, ok := d["userId"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.UserId = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.UserId = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.UserId = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.UserId = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.UserId = &strValue
				default:
					_ = json.Unmarshal(*v, &p.UserId)
				}
			}
		}
		if v, ok := d["action"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.Action = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.Action = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.Action = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.Action = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.Action = &strValue
				default:
					_ = json.Unmarshal(*v, &p.Action)
				}
			}
		}
		if v, ok := d["begin"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Begin)
		}
		if v, ok := d["end"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.End)
		}
		if v, ok := d["longTerm"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.LongTerm)
		}
		if v, ok := d["pageToken"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.PageToken = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.PageToken = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.PageToken = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.PageToken = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.PageToken = &strValue
				default:
					_ = json.Unmarshal(*v, &p.PageToken)
				}
			}
		}
		if v, ok := d["limit"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Limit)
		}
		if v, ok := d["timeOffsetToken"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.TimeOffsetToken = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.TimeOffsetToken = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.TimeOffsetToken = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.TimeOffsetToken = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.TimeOffsetToken = &strValue
				default:
					_ = json.Unmarshal(*v, &p.TimeOffsetToken)
				}
			}
		}
	}
	return nil
}

func NewQueryExecuteStampTaskLogRequestFromJson(data string) (QueryExecuteStampTaskLogRequest, error) {
	req := QueryExecuteStampTaskLogRequest{}
	err := json.Unmarshal([]byte(data), &req)
	if err != nil {
		return QueryExecuteStampTaskLogRequest{}, err
	}
	return req, nil
}

func NewQueryExecuteStampTaskLogRequestFromDict(data map[string]interface{}) QueryExecuteStampTaskLogRequest {
	return QueryExecuteStampTaskLogRequest{
		NamespaceName: func() *string {
			v, ok := data["namespaceName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["namespaceName"])
		}(),
		Service: func() *string {
			v, ok := data["service"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["service"])
		}(),
		Method: func() *string {
			v, ok := data["method"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["method"])
		}(),
		UserId: func() *string {
			v, ok := data["userId"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["userId"])
		}(),
		Action: func() *string {
			v, ok := data["action"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["action"])
		}(),
		Begin: func() *int64 {
			v, ok := data["begin"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["begin"])
		}(),
		End: func() *int64 {
			v, ok := data["end"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["end"])
		}(),
		LongTerm: func() *bool {
			v, ok := data["longTerm"]
			if !ok || v == nil {
				return nil
			}
			return core.CastBool(data["longTerm"])
		}(),
		PageToken: func() *string {
			v, ok := data["pageToken"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["pageToken"])
		}(),
		Limit: func() *int32 {
			v, ok := data["limit"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt32(data["limit"])
		}(),
		TimeOffsetToken: func() *string {
			v, ok := data["timeOffsetToken"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["timeOffsetToken"])
		}(),
	}
}

func (p QueryExecuteStampTaskLogRequest) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"namespaceName":   p.NamespaceName,
		"service":         p.Service,
		"method":          p.Method,
		"userId":          p.UserId,
		"action":          p.Action,
		"begin":           p.Begin,
		"end":             p.End,
		"longTerm":        p.LongTerm,
		"pageToken":       p.PageToken,
		"limit":           p.Limit,
		"timeOffsetToken": p.TimeOffsetToken,
	}
}

func (p QueryExecuteStampTaskLogRequest) Pointer() *QueryExecuteStampTaskLogRequest {
	return &p
}

type CountExecuteStampTaskLogRequest struct {
	ContextStack    *string `json:"contextStack"`
	NamespaceName   *string `json:"namespaceName"`
	Service         *bool   `json:"service"`
	Method          *bool   `json:"method"`
	UserId          *bool   `json:"userId"`
	Action          *bool   `json:"action"`
	Begin           *int64  `json:"begin"`
	End             *int64  `json:"end"`
	LongTerm        *bool   `json:"longTerm"`
	PageToken       *string `json:"pageToken"`
	Limit           *int32  `json:"limit"`
	TimeOffsetToken *string `json:"timeOffsetToken"`
	DryRun          *bool   `json:"dryRun"`
}

func (p *CountExecuteStampTaskLogRequest) UnmarshalJSON(data []byte) error {
	str := string(data)
	if len(str) == 0 {
		*p = CountExecuteStampTaskLogRequest{}
		return nil
	}
	if str[0] == '"' {
		var strVal string
		err := json.Unmarshal(data, &strVal)
		if err != nil {
			return err
		}
		str = strVal
	}
	if str == "null" {
		*p = CountExecuteStampTaskLogRequest{}
	} else {
		*p = CountExecuteStampTaskLogRequest{}
		d := map[string]*json.RawMessage{}
		if err := json.Unmarshal([]byte(str), &d); err != nil {
			return err
		}
		if v, ok := d["namespaceName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.NamespaceName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.NamespaceName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.NamespaceName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.NamespaceName)
				}
			}
		}
		if v, ok := d["service"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Service)
		}
		if v, ok := d["method"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Method)
		}
		if v, ok := d["userId"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.UserId)
		}
		if v, ok := d["action"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Action)
		}
		if v, ok := d["begin"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Begin)
		}
		if v, ok := d["end"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.End)
		}
		if v, ok := d["longTerm"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.LongTerm)
		}
		if v, ok := d["pageToken"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.PageToken = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.PageToken = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.PageToken = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.PageToken = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.PageToken = &strValue
				default:
					_ = json.Unmarshal(*v, &p.PageToken)
				}
			}
		}
		if v, ok := d["limit"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Limit)
		}
		if v, ok := d["timeOffsetToken"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.TimeOffsetToken = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.TimeOffsetToken = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.TimeOffsetToken = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.TimeOffsetToken = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.TimeOffsetToken = &strValue
				default:
					_ = json.Unmarshal(*v, &p.TimeOffsetToken)
				}
			}
		}
	}
	return nil
}

func NewCountExecuteStampTaskLogRequestFromJson(data string) (CountExecuteStampTaskLogRequest, error) {
	req := CountExecuteStampTaskLogRequest{}
	err := json.Unmarshal([]byte(data), &req)
	if err != nil {
		return CountExecuteStampTaskLogRequest{}, err
	}
	return req, nil
}

func NewCountExecuteStampTaskLogRequestFromDict(data map[string]interface{}) CountExecuteStampTaskLogRequest {
	return CountExecuteStampTaskLogRequest{
		NamespaceName: func() *string {
			v, ok := data["namespaceName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["namespaceName"])
		}(),
		Service: func() *bool {
			v, ok := data["service"]
			if !ok || v == nil {
				return nil
			}
			return core.CastBool(data["service"])
		}(),
		Method: func() *bool {
			v, ok := data["method"]
			if !ok || v == nil {
				return nil
			}
			return core.CastBool(data["method"])
		}(),
		UserId: func() *bool {
			v, ok := data["userId"]
			if !ok || v == nil {
				return nil
			}
			return core.CastBool(data["userId"])
		}(),
		Action: func() *bool {
			v, ok := data["action"]
			if !ok || v == nil {
				return nil
			}
			return core.CastBool(data["action"])
		}(),
		Begin: func() *int64 {
			v, ok := data["begin"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["begin"])
		}(),
		End: func() *int64 {
			v, ok := data["end"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["end"])
		}(),
		LongTerm: func() *bool {
			v, ok := data["longTerm"]
			if !ok || v == nil {
				return nil
			}
			return core.CastBool(data["longTerm"])
		}(),
		PageToken: func() *string {
			v, ok := data["pageToken"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["pageToken"])
		}(),
		Limit: func() *int32 {
			v, ok := data["limit"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt32(data["limit"])
		}(),
		TimeOffsetToken: func() *string {
			v, ok := data["timeOffsetToken"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["timeOffsetToken"])
		}(),
	}
}

func (p CountExecuteStampTaskLogRequest) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"namespaceName":   p.NamespaceName,
		"service":         p.Service,
		"method":          p.Method,
		"userId":          p.UserId,
		"action":          p.Action,
		"begin":           p.Begin,
		"end":             p.End,
		"longTerm":        p.LongTerm,
		"pageToken":       p.PageToken,
		"limit":           p.Limit,
		"timeOffsetToken": p.TimeOffsetToken,
	}
}

func (p CountExecuteStampTaskLogRequest) Pointer() *CountExecuteStampTaskLogRequest {
	return &p
}

type QueryInGameLogRequest struct {
	ContextStack       *string        `json:"contextStack"`
	DuplicationAvoider *string        `json:"duplicationAvoider"`
	NamespaceName      *string        `json:"namespaceName"`
	UserId             *string        `json:"userId"`
	Tags               []InGameLogTag `json:"tags"`
	Begin              *int64         `json:"begin"`
	End                *int64         `json:"end"`
	LongTerm           *bool          `json:"longTerm"`
	PageToken          *string        `json:"pageToken"`
	Limit              *int32         `json:"limit"`
	TimeOffsetToken    *string        `json:"timeOffsetToken"`
	DryRun             *bool          `json:"dryRun"`
}

func (p *QueryInGameLogRequest) UnmarshalJSON(data []byte) error {
	str := string(data)
	if len(str) == 0 {
		*p = QueryInGameLogRequest{}
		return nil
	}
	if str[0] == '"' {
		var strVal string
		err := json.Unmarshal(data, &strVal)
		if err != nil {
			return err
		}
		str = strVal
	}
	if str == "null" {
		*p = QueryInGameLogRequest{}
	} else {
		*p = QueryInGameLogRequest{}
		d := map[string]*json.RawMessage{}
		if err := json.Unmarshal([]byte(str), &d); err != nil {
			return err
		}
		if v, ok := d["namespaceName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.NamespaceName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.NamespaceName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.NamespaceName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.NamespaceName)
				}
			}
		}
		if v, ok := d["userId"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.UserId = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.UserId = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.UserId = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.UserId = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.UserId = &strValue
				default:
					_ = json.Unmarshal(*v, &p.UserId)
				}
			}
		}
		if v, ok := d["tags"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Tags)
		}
		if v, ok := d["begin"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Begin)
		}
		if v, ok := d["end"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.End)
		}
		if v, ok := d["longTerm"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.LongTerm)
		}
		if v, ok := d["pageToken"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.PageToken = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.PageToken = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.PageToken = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.PageToken = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.PageToken = &strValue
				default:
					_ = json.Unmarshal(*v, &p.PageToken)
				}
			}
		}
		if v, ok := d["limit"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Limit)
		}
		if v, ok := d["timeOffsetToken"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.TimeOffsetToken = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.TimeOffsetToken = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.TimeOffsetToken = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.TimeOffsetToken = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.TimeOffsetToken = &strValue
				default:
					_ = json.Unmarshal(*v, &p.TimeOffsetToken)
				}
			}
		}
	}
	return nil
}

func NewQueryInGameLogRequestFromJson(data string) (QueryInGameLogRequest, error) {
	req := QueryInGameLogRequest{}
	err := json.Unmarshal([]byte(data), &req)
	if err != nil {
		return QueryInGameLogRequest{}, err
	}
	return req, nil
}

func NewQueryInGameLogRequestFromDict(data map[string]interface{}) QueryInGameLogRequest {
	return QueryInGameLogRequest{
		NamespaceName: func() *string {
			v, ok := data["namespaceName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["namespaceName"])
		}(),
		UserId: func() *string {
			v, ok := data["userId"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["userId"])
		}(),
		Tags: func() []InGameLogTag {
			if data["tags"] == nil {
				return nil
			}
			return CastInGameLogTags(core.CastArray(data["tags"]))
		}(),
		Begin: func() *int64 {
			v, ok := data["begin"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["begin"])
		}(),
		End: func() *int64 {
			v, ok := data["end"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["end"])
		}(),
		LongTerm: func() *bool {
			v, ok := data["longTerm"]
			if !ok || v == nil {
				return nil
			}
			return core.CastBool(data["longTerm"])
		}(),
		PageToken: func() *string {
			v, ok := data["pageToken"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["pageToken"])
		}(),
		Limit: func() *int32 {
			v, ok := data["limit"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt32(data["limit"])
		}(),
		TimeOffsetToken: func() *string {
			v, ok := data["timeOffsetToken"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["timeOffsetToken"])
		}(),
	}
}

func (p QueryInGameLogRequest) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"namespaceName": p.NamespaceName,
		"userId":        p.UserId,
		"tags": CastInGameLogTagsFromDict(
			p.Tags,
		),
		"begin":           p.Begin,
		"end":             p.End,
		"longTerm":        p.LongTerm,
		"pageToken":       p.PageToken,
		"limit":           p.Limit,
		"timeOffsetToken": p.TimeOffsetToken,
	}
}

func (p QueryInGameLogRequest) Pointer() *QueryInGameLogRequest {
	return &p
}

type SendInGameLogRequest struct {
	ContextStack       *string        `json:"contextStack"`
	DuplicationAvoider *string        `json:"duplicationAvoider"`
	NamespaceName      *string        `json:"namespaceName"`
	AccessToken        *string        `json:"accessToken"`
	Tags               []InGameLogTag `json:"tags"`
	Payload            *string        `json:"payload"`
	DryRun             *bool          `json:"dryRun"`
}

func (p *SendInGameLogRequest) UnmarshalJSON(data []byte) error {
	str := string(data)
	if len(str) == 0 {
		*p = SendInGameLogRequest{}
		return nil
	}
	if str[0] == '"' {
		var strVal string
		err := json.Unmarshal(data, &strVal)
		if err != nil {
			return err
		}
		str = strVal
	}
	if str == "null" {
		*p = SendInGameLogRequest{}
	} else {
		*p = SendInGameLogRequest{}
		d := map[string]*json.RawMessage{}
		if err := json.Unmarshal([]byte(str), &d); err != nil {
			return err
		}
		if v, ok := d["namespaceName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.NamespaceName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.NamespaceName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.NamespaceName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.NamespaceName)
				}
			}
		}
		if v, ok := d["accessToken"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.AccessToken = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.AccessToken = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.AccessToken = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.AccessToken = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.AccessToken = &strValue
				default:
					_ = json.Unmarshal(*v, &p.AccessToken)
				}
			}
		}
		if v, ok := d["tags"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Tags)
		}
		if v, ok := d["payload"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.Payload = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.Payload = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.Payload = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.Payload = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.Payload = &strValue
				default:
					_ = json.Unmarshal(*v, &p.Payload)
				}
			}
		}
	}
	return nil
}

func NewSendInGameLogRequestFromJson(data string) (SendInGameLogRequest, error) {
	req := SendInGameLogRequest{}
	err := json.Unmarshal([]byte(data), &req)
	if err != nil {
		return SendInGameLogRequest{}, err
	}
	return req, nil
}

func NewSendInGameLogRequestFromDict(data map[string]interface{}) SendInGameLogRequest {
	return SendInGameLogRequest{
		NamespaceName: func() *string {
			v, ok := data["namespaceName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["namespaceName"])
		}(),
		AccessToken: func() *string {
			v, ok := data["accessToken"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["accessToken"])
		}(),
		Tags: func() []InGameLogTag {
			if data["tags"] == nil {
				return nil
			}
			return CastInGameLogTags(core.CastArray(data["tags"]))
		}(),
		Payload: func() *string {
			v, ok := data["payload"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["payload"])
		}(),
	}
}

func (p SendInGameLogRequest) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"namespaceName": p.NamespaceName,
		"accessToken":   p.AccessToken,
		"tags": CastInGameLogTagsFromDict(
			p.Tags,
		),
		"payload": p.Payload,
	}
}

func (p SendInGameLogRequest) Pointer() *SendInGameLogRequest {
	return &p
}

type SendInGameLogByUserIdRequest struct {
	ContextStack       *string        `json:"contextStack"`
	DuplicationAvoider *string        `json:"duplicationAvoider"`
	NamespaceName      *string        `json:"namespaceName"`
	UserId             *string        `json:"userId"`
	Tags               []InGameLogTag `json:"tags"`
	Payload            *string        `json:"payload"`
	TimeOffsetToken    *string        `json:"timeOffsetToken"`
	DryRun             *bool          `json:"dryRun"`
}

func (p *SendInGameLogByUserIdRequest) UnmarshalJSON(data []byte) error {
	str := string(data)
	if len(str) == 0 {
		*p = SendInGameLogByUserIdRequest{}
		return nil
	}
	if str[0] == '"' {
		var strVal string
		err := json.Unmarshal(data, &strVal)
		if err != nil {
			return err
		}
		str = strVal
	}
	if str == "null" {
		*p = SendInGameLogByUserIdRequest{}
	} else {
		*p = SendInGameLogByUserIdRequest{}
		d := map[string]*json.RawMessage{}
		if err := json.Unmarshal([]byte(str), &d); err != nil {
			return err
		}
		if v, ok := d["namespaceName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.NamespaceName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.NamespaceName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.NamespaceName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.NamespaceName)
				}
			}
		}
		if v, ok := d["userId"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.UserId = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.UserId = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.UserId = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.UserId = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.UserId = &strValue
				default:
					_ = json.Unmarshal(*v, &p.UserId)
				}
			}
		}
		if v, ok := d["tags"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Tags)
		}
		if v, ok := d["payload"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.Payload = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.Payload = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.Payload = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.Payload = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.Payload = &strValue
				default:
					_ = json.Unmarshal(*v, &p.Payload)
				}
			}
		}
		if v, ok := d["timeOffsetToken"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.TimeOffsetToken = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.TimeOffsetToken = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.TimeOffsetToken = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.TimeOffsetToken = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.TimeOffsetToken = &strValue
				default:
					_ = json.Unmarshal(*v, &p.TimeOffsetToken)
				}
			}
		}
	}
	return nil
}

func NewSendInGameLogByUserIdRequestFromJson(data string) (SendInGameLogByUserIdRequest, error) {
	req := SendInGameLogByUserIdRequest{}
	err := json.Unmarshal([]byte(data), &req)
	if err != nil {
		return SendInGameLogByUserIdRequest{}, err
	}
	return req, nil
}

func NewSendInGameLogByUserIdRequestFromDict(data map[string]interface{}) SendInGameLogByUserIdRequest {
	return SendInGameLogByUserIdRequest{
		NamespaceName: func() *string {
			v, ok := data["namespaceName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["namespaceName"])
		}(),
		UserId: func() *string {
			v, ok := data["userId"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["userId"])
		}(),
		Tags: func() []InGameLogTag {
			if data["tags"] == nil {
				return nil
			}
			return CastInGameLogTags(core.CastArray(data["tags"]))
		}(),
		Payload: func() *string {
			v, ok := data["payload"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["payload"])
		}(),
		TimeOffsetToken: func() *string {
			v, ok := data["timeOffsetToken"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["timeOffsetToken"])
		}(),
	}
}

func (p SendInGameLogByUserIdRequest) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"namespaceName": p.NamespaceName,
		"userId":        p.UserId,
		"tags": CastInGameLogTagsFromDict(
			p.Tags,
		),
		"payload":         p.Payload,
		"timeOffsetToken": p.TimeOffsetToken,
	}
}

func (p SendInGameLogByUserIdRequest) Pointer() *SendInGameLogByUserIdRequest {
	return &p
}

type QueryAccessLogWithTelemetryRequest struct {
	ContextStack    *string `json:"contextStack"`
	NamespaceName   *string `json:"namespaceName"`
	UserId          *string `json:"userId"`
	Begin           *int64  `json:"begin"`
	End             *int64  `json:"end"`
	LongTerm        *bool   `json:"longTerm"`
	PageToken       *string `json:"pageToken"`
	Limit           *int32  `json:"limit"`
	TimeOffsetToken *string `json:"timeOffsetToken"`
	DryRun          *bool   `json:"dryRun"`
}

func (p *QueryAccessLogWithTelemetryRequest) UnmarshalJSON(data []byte) error {
	str := string(data)
	if len(str) == 0 {
		*p = QueryAccessLogWithTelemetryRequest{}
		return nil
	}
	if str[0] == '"' {
		var strVal string
		err := json.Unmarshal(data, &strVal)
		if err != nil {
			return err
		}
		str = strVal
	}
	if str == "null" {
		*p = QueryAccessLogWithTelemetryRequest{}
	} else {
		*p = QueryAccessLogWithTelemetryRequest{}
		d := map[string]*json.RawMessage{}
		if err := json.Unmarshal([]byte(str), &d); err != nil {
			return err
		}
		if v, ok := d["namespaceName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.NamespaceName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.NamespaceName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.NamespaceName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.NamespaceName)
				}
			}
		}
		if v, ok := d["userId"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.UserId = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.UserId = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.UserId = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.UserId = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.UserId = &strValue
				default:
					_ = json.Unmarshal(*v, &p.UserId)
				}
			}
		}
		if v, ok := d["begin"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Begin)
		}
		if v, ok := d["end"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.End)
		}
		if v, ok := d["longTerm"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.LongTerm)
		}
		if v, ok := d["pageToken"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.PageToken = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.PageToken = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.PageToken = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.PageToken = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.PageToken = &strValue
				default:
					_ = json.Unmarshal(*v, &p.PageToken)
				}
			}
		}
		if v, ok := d["limit"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Limit)
		}
		if v, ok := d["timeOffsetToken"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.TimeOffsetToken = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.TimeOffsetToken = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.TimeOffsetToken = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.TimeOffsetToken = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.TimeOffsetToken = &strValue
				default:
					_ = json.Unmarshal(*v, &p.TimeOffsetToken)
				}
			}
		}
	}
	return nil
}

func NewQueryAccessLogWithTelemetryRequestFromJson(data string) (QueryAccessLogWithTelemetryRequest, error) {
	req := QueryAccessLogWithTelemetryRequest{}
	err := json.Unmarshal([]byte(data), &req)
	if err != nil {
		return QueryAccessLogWithTelemetryRequest{}, err
	}
	return req, nil
}

func NewQueryAccessLogWithTelemetryRequestFromDict(data map[string]interface{}) QueryAccessLogWithTelemetryRequest {
	return QueryAccessLogWithTelemetryRequest{
		NamespaceName: func() *string {
			v, ok := data["namespaceName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["namespaceName"])
		}(),
		UserId: func() *string {
			v, ok := data["userId"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["userId"])
		}(),
		Begin: func() *int64 {
			v, ok := data["begin"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["begin"])
		}(),
		End: func() *int64 {
			v, ok := data["end"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["end"])
		}(),
		LongTerm: func() *bool {
			v, ok := data["longTerm"]
			if !ok || v == nil {
				return nil
			}
			return core.CastBool(data["longTerm"])
		}(),
		PageToken: func() *string {
			v, ok := data["pageToken"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["pageToken"])
		}(),
		Limit: func() *int32 {
			v, ok := data["limit"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt32(data["limit"])
		}(),
		TimeOffsetToken: func() *string {
			v, ok := data["timeOffsetToken"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["timeOffsetToken"])
		}(),
	}
}

func (p QueryAccessLogWithTelemetryRequest) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"namespaceName":   p.NamespaceName,
		"userId":          p.UserId,
		"begin":           p.Begin,
		"end":             p.End,
		"longTerm":        p.LongTerm,
		"pageToken":       p.PageToken,
		"limit":           p.Limit,
		"timeOffsetToken": p.TimeOffsetToken,
	}
}

func (p QueryAccessLogWithTelemetryRequest) Pointer() *QueryAccessLogWithTelemetryRequest {
	return &p
}

type DescribeInsightsRequest struct {
	ContextStack  *string `json:"contextStack"`
	NamespaceName *string `json:"namespaceName"`
	PageToken     *string `json:"pageToken"`
	Limit         *int32  `json:"limit"`
	DryRun        *bool   `json:"dryRun"`
}

func (p *DescribeInsightsRequest) UnmarshalJSON(data []byte) error {
	str := string(data)
	if len(str) == 0 {
		*p = DescribeInsightsRequest{}
		return nil
	}
	if str[0] == '"' {
		var strVal string
		err := json.Unmarshal(data, &strVal)
		if err != nil {
			return err
		}
		str = strVal
	}
	if str == "null" {
		*p = DescribeInsightsRequest{}
	} else {
		*p = DescribeInsightsRequest{}
		d := map[string]*json.RawMessage{}
		if err := json.Unmarshal([]byte(str), &d); err != nil {
			return err
		}
		if v, ok := d["namespaceName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.NamespaceName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.NamespaceName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.NamespaceName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.NamespaceName)
				}
			}
		}
		if v, ok := d["pageToken"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.PageToken = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.PageToken = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.PageToken = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.PageToken = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.PageToken = &strValue
				default:
					_ = json.Unmarshal(*v, &p.PageToken)
				}
			}
		}
		if v, ok := d["limit"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Limit)
		}
	}
	return nil
}

func NewDescribeInsightsRequestFromJson(data string) (DescribeInsightsRequest, error) {
	req := DescribeInsightsRequest{}
	err := json.Unmarshal([]byte(data), &req)
	if err != nil {
		return DescribeInsightsRequest{}, err
	}
	return req, nil
}

func NewDescribeInsightsRequestFromDict(data map[string]interface{}) DescribeInsightsRequest {
	return DescribeInsightsRequest{
		NamespaceName: func() *string {
			v, ok := data["namespaceName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["namespaceName"])
		}(),
		PageToken: func() *string {
			v, ok := data["pageToken"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["pageToken"])
		}(),
		Limit: func() *int32 {
			v, ok := data["limit"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt32(data["limit"])
		}(),
	}
}

func (p DescribeInsightsRequest) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"namespaceName": p.NamespaceName,
		"pageToken":     p.PageToken,
		"limit":         p.Limit,
	}
}

func (p DescribeInsightsRequest) Pointer() *DescribeInsightsRequest {
	return &p
}

type CreateInsightRequest struct {
	ContextStack  *string `json:"contextStack"`
	NamespaceName *string `json:"namespaceName"`
	DryRun        *bool   `json:"dryRun"`
}

func (p *CreateInsightRequest) UnmarshalJSON(data []byte) error {
	str := string(data)
	if len(str) == 0 {
		*p = CreateInsightRequest{}
		return nil
	}
	if str[0] == '"' {
		var strVal string
		err := json.Unmarshal(data, &strVal)
		if err != nil {
			return err
		}
		str = strVal
	}
	if str == "null" {
		*p = CreateInsightRequest{}
	} else {
		*p = CreateInsightRequest{}
		d := map[string]*json.RawMessage{}
		if err := json.Unmarshal([]byte(str), &d); err != nil {
			return err
		}
		if v, ok := d["namespaceName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.NamespaceName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.NamespaceName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.NamespaceName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.NamespaceName)
				}
			}
		}
	}
	return nil
}

func NewCreateInsightRequestFromJson(data string) (CreateInsightRequest, error) {
	req := CreateInsightRequest{}
	err := json.Unmarshal([]byte(data), &req)
	if err != nil {
		return CreateInsightRequest{}, err
	}
	return req, nil
}

func NewCreateInsightRequestFromDict(data map[string]interface{}) CreateInsightRequest {
	return CreateInsightRequest{
		NamespaceName: func() *string {
			v, ok := data["namespaceName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["namespaceName"])
		}(),
	}
}

func (p CreateInsightRequest) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"namespaceName": p.NamespaceName,
	}
}

func (p CreateInsightRequest) Pointer() *CreateInsightRequest {
	return &p
}

type GetInsightRequest struct {
	ContextStack  *string `json:"contextStack"`
	NamespaceName *string `json:"namespaceName"`
	InsightName   *string `json:"insightName"`
	DryRun        *bool   `json:"dryRun"`
}

func (p *GetInsightRequest) UnmarshalJSON(data []byte) error {
	str := string(data)
	if len(str) == 0 {
		*p = GetInsightRequest{}
		return nil
	}
	if str[0] == '"' {
		var strVal string
		err := json.Unmarshal(data, &strVal)
		if err != nil {
			return err
		}
		str = strVal
	}
	if str == "null" {
		*p = GetInsightRequest{}
	} else {
		*p = GetInsightRequest{}
		d := map[string]*json.RawMessage{}
		if err := json.Unmarshal([]byte(str), &d); err != nil {
			return err
		}
		if v, ok := d["namespaceName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.NamespaceName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.NamespaceName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.NamespaceName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.NamespaceName)
				}
			}
		}
		if v, ok := d["insightName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.InsightName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.InsightName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.InsightName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.InsightName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.InsightName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.InsightName)
				}
			}
		}
	}
	return nil
}

func NewGetInsightRequestFromJson(data string) (GetInsightRequest, error) {
	req := GetInsightRequest{}
	err := json.Unmarshal([]byte(data), &req)
	if err != nil {
		return GetInsightRequest{}, err
	}
	return req, nil
}

func NewGetInsightRequestFromDict(data map[string]interface{}) GetInsightRequest {
	return GetInsightRequest{
		NamespaceName: func() *string {
			v, ok := data["namespaceName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["namespaceName"])
		}(),
		InsightName: func() *string {
			v, ok := data["insightName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["insightName"])
		}(),
	}
}

func (p GetInsightRequest) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"namespaceName": p.NamespaceName,
		"insightName":   p.InsightName,
	}
}

func (p GetInsightRequest) Pointer() *GetInsightRequest {
	return &p
}

type DeleteInsightRequest struct {
	ContextStack  *string `json:"contextStack"`
	NamespaceName *string `json:"namespaceName"`
	InsightName   *string `json:"insightName"`
	DryRun        *bool   `json:"dryRun"`
}

func (p *DeleteInsightRequest) UnmarshalJSON(data []byte) error {
	str := string(data)
	if len(str) == 0 {
		*p = DeleteInsightRequest{}
		return nil
	}
	if str[0] == '"' {
		var strVal string
		err := json.Unmarshal(data, &strVal)
		if err != nil {
			return err
		}
		str = strVal
	}
	if str == "null" {
		*p = DeleteInsightRequest{}
	} else {
		*p = DeleteInsightRequest{}
		d := map[string]*json.RawMessage{}
		if err := json.Unmarshal([]byte(str), &d); err != nil {
			return err
		}
		if v, ok := d["namespaceName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.NamespaceName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.NamespaceName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.NamespaceName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.NamespaceName)
				}
			}
		}
		if v, ok := d["insightName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.InsightName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.InsightName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.InsightName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.InsightName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.InsightName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.InsightName)
				}
			}
		}
	}
	return nil
}

func NewDeleteInsightRequestFromJson(data string) (DeleteInsightRequest, error) {
	req := DeleteInsightRequest{}
	err := json.Unmarshal([]byte(data), &req)
	if err != nil {
		return DeleteInsightRequest{}, err
	}
	return req, nil
}

func NewDeleteInsightRequestFromDict(data map[string]interface{}) DeleteInsightRequest {
	return DeleteInsightRequest{
		NamespaceName: func() *string {
			v, ok := data["namespaceName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["namespaceName"])
		}(),
		InsightName: func() *string {
			v, ok := data["insightName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["insightName"])
		}(),
	}
}

func (p DeleteInsightRequest) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"namespaceName": p.NamespaceName,
		"insightName":   p.InsightName,
	}
}

func (p DeleteInsightRequest) Pointer() *DeleteInsightRequest {
	return &p
}

type DescribeFacetModelsRequest struct {
	ContextStack  *string `json:"contextStack"`
	NamespaceName *string `json:"namespaceName"`
	NamePrefix    *string `json:"namePrefix"`
	PageToken     *string `json:"pageToken"`
	Limit         *int32  `json:"limit"`
	DryRun        *bool   `json:"dryRun"`
}

func (p *DescribeFacetModelsRequest) UnmarshalJSON(data []byte) error {
	str := string(data)
	if len(str) == 0 {
		*p = DescribeFacetModelsRequest{}
		return nil
	}
	if str[0] == '"' {
		var strVal string
		err := json.Unmarshal(data, &strVal)
		if err != nil {
			return err
		}
		str = strVal
	}
	if str == "null" {
		*p = DescribeFacetModelsRequest{}
	} else {
		*p = DescribeFacetModelsRequest{}
		d := map[string]*json.RawMessage{}
		if err := json.Unmarshal([]byte(str), &d); err != nil {
			return err
		}
		if v, ok := d["namespaceName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.NamespaceName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.NamespaceName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.NamespaceName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.NamespaceName)
				}
			}
		}
		if v, ok := d["namePrefix"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.NamePrefix = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.NamePrefix = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.NamePrefix = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.NamePrefix = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.NamePrefix = &strValue
				default:
					_ = json.Unmarshal(*v, &p.NamePrefix)
				}
			}
		}
		if v, ok := d["pageToken"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.PageToken = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.PageToken = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.PageToken = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.PageToken = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.PageToken = &strValue
				default:
					_ = json.Unmarshal(*v, &p.PageToken)
				}
			}
		}
		if v, ok := d["limit"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Limit)
		}
	}
	return nil
}

func NewDescribeFacetModelsRequestFromJson(data string) (DescribeFacetModelsRequest, error) {
	req := DescribeFacetModelsRequest{}
	err := json.Unmarshal([]byte(data), &req)
	if err != nil {
		return DescribeFacetModelsRequest{}, err
	}
	return req, nil
}

func NewDescribeFacetModelsRequestFromDict(data map[string]interface{}) DescribeFacetModelsRequest {
	return DescribeFacetModelsRequest{
		NamespaceName: func() *string {
			v, ok := data["namespaceName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["namespaceName"])
		}(),
		NamePrefix: func() *string {
			v, ok := data["namePrefix"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["namePrefix"])
		}(),
		PageToken: func() *string {
			v, ok := data["pageToken"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["pageToken"])
		}(),
		Limit: func() *int32 {
			v, ok := data["limit"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt32(data["limit"])
		}(),
	}
}

func (p DescribeFacetModelsRequest) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"namespaceName": p.NamespaceName,
		"namePrefix":    p.NamePrefix,
		"pageToken":     p.PageToken,
		"limit":         p.Limit,
	}
}

func (p DescribeFacetModelsRequest) Pointer() *DescribeFacetModelsRequest {
	return &p
}

type CreateFacetModelRequest struct {
	ContextStack  *string `json:"contextStack"`
	NamespaceName *string `json:"namespaceName"`
	Field         *string `json:"field"`
	Type          *string `json:"type"`
	DisplayName   *string `json:"displayName"`
	Order         *int32  `json:"order"`
	DryRun        *bool   `json:"dryRun"`
}

func (p *CreateFacetModelRequest) UnmarshalJSON(data []byte) error {
	str := string(data)
	if len(str) == 0 {
		*p = CreateFacetModelRequest{}
		return nil
	}
	if str[0] == '"' {
		var strVal string
		err := json.Unmarshal(data, &strVal)
		if err != nil {
			return err
		}
		str = strVal
	}
	if str == "null" {
		*p = CreateFacetModelRequest{}
	} else {
		*p = CreateFacetModelRequest{}
		d := map[string]*json.RawMessage{}
		if err := json.Unmarshal([]byte(str), &d); err != nil {
			return err
		}
		if v, ok := d["namespaceName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.NamespaceName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.NamespaceName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.NamespaceName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.NamespaceName)
				}
			}
		}
		if v, ok := d["field"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.Field = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.Field = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.Field = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.Field = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.Field = &strValue
				default:
					_ = json.Unmarshal(*v, &p.Field)
				}
			}
		}
		if v, ok := d["type"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.Type = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.Type = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.Type = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.Type = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.Type = &strValue
				default:
					_ = json.Unmarshal(*v, &p.Type)
				}
			}
		}
		if v, ok := d["displayName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.DisplayName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.DisplayName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.DisplayName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.DisplayName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.DisplayName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.DisplayName)
				}
			}
		}
		if v, ok := d["order"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Order)
		}
	}
	return nil
}

func NewCreateFacetModelRequestFromJson(data string) (CreateFacetModelRequest, error) {
	req := CreateFacetModelRequest{}
	err := json.Unmarshal([]byte(data), &req)
	if err != nil {
		return CreateFacetModelRequest{}, err
	}
	return req, nil
}

func NewCreateFacetModelRequestFromDict(data map[string]interface{}) CreateFacetModelRequest {
	return CreateFacetModelRequest{
		NamespaceName: func() *string {
			v, ok := data["namespaceName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["namespaceName"])
		}(),
		Field: func() *string {
			v, ok := data["field"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["field"])
		}(),
		Type: func() *string {
			v, ok := data["type"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["type"])
		}(),
		DisplayName: func() *string {
			v, ok := data["displayName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["displayName"])
		}(),
		Order: func() *int32 {
			v, ok := data["order"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt32(data["order"])
		}(),
	}
}

func (p CreateFacetModelRequest) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"namespaceName": p.NamespaceName,
		"field":         p.Field,
		"type":          p.Type,
		"displayName":   p.DisplayName,
		"order":         p.Order,
	}
}

func (p CreateFacetModelRequest) Pointer() *CreateFacetModelRequest {
	return &p
}

type GetFacetModelRequest struct {
	ContextStack  *string `json:"contextStack"`
	NamespaceName *string `json:"namespaceName"`
	Field         *string `json:"field"`
	DryRun        *bool   `json:"dryRun"`
}

func (p *GetFacetModelRequest) UnmarshalJSON(data []byte) error {
	str := string(data)
	if len(str) == 0 {
		*p = GetFacetModelRequest{}
		return nil
	}
	if str[0] == '"' {
		var strVal string
		err := json.Unmarshal(data, &strVal)
		if err != nil {
			return err
		}
		str = strVal
	}
	if str == "null" {
		*p = GetFacetModelRequest{}
	} else {
		*p = GetFacetModelRequest{}
		d := map[string]*json.RawMessage{}
		if err := json.Unmarshal([]byte(str), &d); err != nil {
			return err
		}
		if v, ok := d["namespaceName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.NamespaceName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.NamespaceName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.NamespaceName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.NamespaceName)
				}
			}
		}
		if v, ok := d["field"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.Field = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.Field = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.Field = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.Field = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.Field = &strValue
				default:
					_ = json.Unmarshal(*v, &p.Field)
				}
			}
		}
	}
	return nil
}

func NewGetFacetModelRequestFromJson(data string) (GetFacetModelRequest, error) {
	req := GetFacetModelRequest{}
	err := json.Unmarshal([]byte(data), &req)
	if err != nil {
		return GetFacetModelRequest{}, err
	}
	return req, nil
}

func NewGetFacetModelRequestFromDict(data map[string]interface{}) GetFacetModelRequest {
	return GetFacetModelRequest{
		NamespaceName: func() *string {
			v, ok := data["namespaceName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["namespaceName"])
		}(),
		Field: func() *string {
			v, ok := data["field"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["field"])
		}(),
	}
}

func (p GetFacetModelRequest) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"namespaceName": p.NamespaceName,
		"field":         p.Field,
	}
}

func (p GetFacetModelRequest) Pointer() *GetFacetModelRequest {
	return &p
}

type UpdateFacetModelRequest struct {
	ContextStack  *string `json:"contextStack"`
	NamespaceName *string `json:"namespaceName"`
	Field         *string `json:"field"`
	Type          *string `json:"type"`
	DisplayName   *string `json:"displayName"`
	Order         *int32  `json:"order"`
	DryRun        *bool   `json:"dryRun"`
}

func (p *UpdateFacetModelRequest) UnmarshalJSON(data []byte) error {
	str := string(data)
	if len(str) == 0 {
		*p = UpdateFacetModelRequest{}
		return nil
	}
	if str[0] == '"' {
		var strVal string
		err := json.Unmarshal(data, &strVal)
		if err != nil {
			return err
		}
		str = strVal
	}
	if str == "null" {
		*p = UpdateFacetModelRequest{}
	} else {
		*p = UpdateFacetModelRequest{}
		d := map[string]*json.RawMessage{}
		if err := json.Unmarshal([]byte(str), &d); err != nil {
			return err
		}
		if v, ok := d["namespaceName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.NamespaceName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.NamespaceName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.NamespaceName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.NamespaceName)
				}
			}
		}
		if v, ok := d["field"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.Field = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.Field = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.Field = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.Field = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.Field = &strValue
				default:
					_ = json.Unmarshal(*v, &p.Field)
				}
			}
		}
		if v, ok := d["type"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.Type = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.Type = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.Type = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.Type = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.Type = &strValue
				default:
					_ = json.Unmarshal(*v, &p.Type)
				}
			}
		}
		if v, ok := d["displayName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.DisplayName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.DisplayName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.DisplayName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.DisplayName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.DisplayName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.DisplayName)
				}
			}
		}
		if v, ok := d["order"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Order)
		}
	}
	return nil
}

func NewUpdateFacetModelRequestFromJson(data string) (UpdateFacetModelRequest, error) {
	req := UpdateFacetModelRequest{}
	err := json.Unmarshal([]byte(data), &req)
	if err != nil {
		return UpdateFacetModelRequest{}, err
	}
	return req, nil
}

func NewUpdateFacetModelRequestFromDict(data map[string]interface{}) UpdateFacetModelRequest {
	return UpdateFacetModelRequest{
		NamespaceName: func() *string {
			v, ok := data["namespaceName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["namespaceName"])
		}(),
		Field: func() *string {
			v, ok := data["field"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["field"])
		}(),
		Type: func() *string {
			v, ok := data["type"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["type"])
		}(),
		DisplayName: func() *string {
			v, ok := data["displayName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["displayName"])
		}(),
		Order: func() *int32 {
			v, ok := data["order"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt32(data["order"])
		}(),
	}
}

func (p UpdateFacetModelRequest) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"namespaceName": p.NamespaceName,
		"field":         p.Field,
		"type":          p.Type,
		"displayName":   p.DisplayName,
		"order":         p.Order,
	}
}

func (p UpdateFacetModelRequest) Pointer() *UpdateFacetModelRequest {
	return &p
}

type DeleteFacetModelRequest struct {
	ContextStack  *string `json:"contextStack"`
	NamespaceName *string `json:"namespaceName"`
	Field         *string `json:"field"`
	DryRun        *bool   `json:"dryRun"`
}

func (p *DeleteFacetModelRequest) UnmarshalJSON(data []byte) error {
	str := string(data)
	if len(str) == 0 {
		*p = DeleteFacetModelRequest{}
		return nil
	}
	if str[0] == '"' {
		var strVal string
		err := json.Unmarshal(data, &strVal)
		if err != nil {
			return err
		}
		str = strVal
	}
	if str == "null" {
		*p = DeleteFacetModelRequest{}
	} else {
		*p = DeleteFacetModelRequest{}
		d := map[string]*json.RawMessage{}
		if err := json.Unmarshal([]byte(str), &d); err != nil {
			return err
		}
		if v, ok := d["namespaceName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.NamespaceName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.NamespaceName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.NamespaceName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.NamespaceName)
				}
			}
		}
		if v, ok := d["field"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.Field = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.Field = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.Field = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.Field = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.Field = &strValue
				default:
					_ = json.Unmarshal(*v, &p.Field)
				}
			}
		}
	}
	return nil
}

func NewDeleteFacetModelRequestFromJson(data string) (DeleteFacetModelRequest, error) {
	req := DeleteFacetModelRequest{}
	err := json.Unmarshal([]byte(data), &req)
	if err != nil {
		return DeleteFacetModelRequest{}, err
	}
	return req, nil
}

func NewDeleteFacetModelRequestFromDict(data map[string]interface{}) DeleteFacetModelRequest {
	return DeleteFacetModelRequest{
		NamespaceName: func() *string {
			v, ok := data["namespaceName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["namespaceName"])
		}(),
		Field: func() *string {
			v, ok := data["field"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["field"])
		}(),
	}
}

func (p DeleteFacetModelRequest) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"namespaceName": p.NamespaceName,
		"field":         p.Field,
	}
}

func (p DeleteFacetModelRequest) Pointer() *DeleteFacetModelRequest {
	return &p
}

type DescribeDashboardsRequest struct {
	ContextStack  *string `json:"contextStack"`
	NamespaceName *string `json:"namespaceName"`
	NamePrefix    *string `json:"namePrefix"`
	PageToken     *string `json:"pageToken"`
	Limit         *int32  `json:"limit"`
	DryRun        *bool   `json:"dryRun"`
}

func (p *DescribeDashboardsRequest) UnmarshalJSON(data []byte) error {
	str := string(data)
	if len(str) == 0 {
		*p = DescribeDashboardsRequest{}
		return nil
	}
	if str[0] == '"' {
		var strVal string
		err := json.Unmarshal(data, &strVal)
		if err != nil {
			return err
		}
		str = strVal
	}
	if str == "null" {
		*p = DescribeDashboardsRequest{}
	} else {
		*p = DescribeDashboardsRequest{}
		d := map[string]*json.RawMessage{}
		if err := json.Unmarshal([]byte(str), &d); err != nil {
			return err
		}
		if v, ok := d["namespaceName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.NamespaceName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.NamespaceName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.NamespaceName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.NamespaceName)
				}
			}
		}
		if v, ok := d["namePrefix"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.NamePrefix = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.NamePrefix = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.NamePrefix = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.NamePrefix = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.NamePrefix = &strValue
				default:
					_ = json.Unmarshal(*v, &p.NamePrefix)
				}
			}
		}
		if v, ok := d["pageToken"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.PageToken = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.PageToken = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.PageToken = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.PageToken = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.PageToken = &strValue
				default:
					_ = json.Unmarshal(*v, &p.PageToken)
				}
			}
		}
		if v, ok := d["limit"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Limit)
		}
	}
	return nil
}

func NewDescribeDashboardsRequestFromJson(data string) (DescribeDashboardsRequest, error) {
	req := DescribeDashboardsRequest{}
	err := json.Unmarshal([]byte(data), &req)
	if err != nil {
		return DescribeDashboardsRequest{}, err
	}
	return req, nil
}

func NewDescribeDashboardsRequestFromDict(data map[string]interface{}) DescribeDashboardsRequest {
	return DescribeDashboardsRequest{
		NamespaceName: func() *string {
			v, ok := data["namespaceName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["namespaceName"])
		}(),
		NamePrefix: func() *string {
			v, ok := data["namePrefix"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["namePrefix"])
		}(),
		PageToken: func() *string {
			v, ok := data["pageToken"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["pageToken"])
		}(),
		Limit: func() *int32 {
			v, ok := data["limit"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt32(data["limit"])
		}(),
	}
}

func (p DescribeDashboardsRequest) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"namespaceName": p.NamespaceName,
		"namePrefix":    p.NamePrefix,
		"pageToken":     p.PageToken,
		"limit":         p.Limit,
	}
}

func (p DescribeDashboardsRequest) Pointer() *DescribeDashboardsRequest {
	return &p
}

type CreateDashboardRequest struct {
	ContextStack  *string `json:"contextStack"`
	NamespaceName *string `json:"namespaceName"`
	DisplayName   *string `json:"displayName"`
	Description   *string `json:"description"`
	DryRun        *bool   `json:"dryRun"`
}

func (p *CreateDashboardRequest) UnmarshalJSON(data []byte) error {
	str := string(data)
	if len(str) == 0 {
		*p = CreateDashboardRequest{}
		return nil
	}
	if str[0] == '"' {
		var strVal string
		err := json.Unmarshal(data, &strVal)
		if err != nil {
			return err
		}
		str = strVal
	}
	if str == "null" {
		*p = CreateDashboardRequest{}
	} else {
		*p = CreateDashboardRequest{}
		d := map[string]*json.RawMessage{}
		if err := json.Unmarshal([]byte(str), &d); err != nil {
			return err
		}
		if v, ok := d["namespaceName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.NamespaceName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.NamespaceName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.NamespaceName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.NamespaceName)
				}
			}
		}
		if v, ok := d["displayName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.DisplayName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.DisplayName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.DisplayName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.DisplayName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.DisplayName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.DisplayName)
				}
			}
		}
		if v, ok := d["description"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.Description = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.Description = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.Description = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.Description = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.Description = &strValue
				default:
					_ = json.Unmarshal(*v, &p.Description)
				}
			}
		}
	}
	return nil
}

func NewCreateDashboardRequestFromJson(data string) (CreateDashboardRequest, error) {
	req := CreateDashboardRequest{}
	err := json.Unmarshal([]byte(data), &req)
	if err != nil {
		return CreateDashboardRequest{}, err
	}
	return req, nil
}

func NewCreateDashboardRequestFromDict(data map[string]interface{}) CreateDashboardRequest {
	return CreateDashboardRequest{
		NamespaceName: func() *string {
			v, ok := data["namespaceName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["namespaceName"])
		}(),
		DisplayName: func() *string {
			v, ok := data["displayName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["displayName"])
		}(),
		Description: func() *string {
			v, ok := data["description"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["description"])
		}(),
	}
}

func (p CreateDashboardRequest) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"namespaceName": p.NamespaceName,
		"displayName":   p.DisplayName,
		"description":   p.Description,
	}
}

func (p CreateDashboardRequest) Pointer() *CreateDashboardRequest {
	return &p
}

type GetDashboardRequest struct {
	ContextStack  *string `json:"contextStack"`
	NamespaceName *string `json:"namespaceName"`
	DashboardName *string `json:"dashboardName"`
	DryRun        *bool   `json:"dryRun"`
}

func (p *GetDashboardRequest) UnmarshalJSON(data []byte) error {
	str := string(data)
	if len(str) == 0 {
		*p = GetDashboardRequest{}
		return nil
	}
	if str[0] == '"' {
		var strVal string
		err := json.Unmarshal(data, &strVal)
		if err != nil {
			return err
		}
		str = strVal
	}
	if str == "null" {
		*p = GetDashboardRequest{}
	} else {
		*p = GetDashboardRequest{}
		d := map[string]*json.RawMessage{}
		if err := json.Unmarshal([]byte(str), &d); err != nil {
			return err
		}
		if v, ok := d["namespaceName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.NamespaceName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.NamespaceName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.NamespaceName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.NamespaceName)
				}
			}
		}
		if v, ok := d["dashboardName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.DashboardName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.DashboardName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.DashboardName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.DashboardName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.DashboardName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.DashboardName)
				}
			}
		}
	}
	return nil
}

func NewGetDashboardRequestFromJson(data string) (GetDashboardRequest, error) {
	req := GetDashboardRequest{}
	err := json.Unmarshal([]byte(data), &req)
	if err != nil {
		return GetDashboardRequest{}, err
	}
	return req, nil
}

func NewGetDashboardRequestFromDict(data map[string]interface{}) GetDashboardRequest {
	return GetDashboardRequest{
		NamespaceName: func() *string {
			v, ok := data["namespaceName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["namespaceName"])
		}(),
		DashboardName: func() *string {
			v, ok := data["dashboardName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["dashboardName"])
		}(),
	}
}

func (p GetDashboardRequest) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"namespaceName": p.NamespaceName,
		"dashboardName": p.DashboardName,
	}
}

func (p GetDashboardRequest) Pointer() *GetDashboardRequest {
	return &p
}

type UpdateDashboardRequest struct {
	ContextStack  *string `json:"contextStack"`
	NamespaceName *string `json:"namespaceName"`
	DashboardName *string `json:"dashboardName"`
	DisplayName   *string `json:"displayName"`
	Description   *string `json:"description"`
	Payload       *string `json:"payload"`
	DryRun        *bool   `json:"dryRun"`
}

func (p *UpdateDashboardRequest) UnmarshalJSON(data []byte) error {
	str := string(data)
	if len(str) == 0 {
		*p = UpdateDashboardRequest{}
		return nil
	}
	if str[0] == '"' {
		var strVal string
		err := json.Unmarshal(data, &strVal)
		if err != nil {
			return err
		}
		str = strVal
	}
	if str == "null" {
		*p = UpdateDashboardRequest{}
	} else {
		*p = UpdateDashboardRequest{}
		d := map[string]*json.RawMessage{}
		if err := json.Unmarshal([]byte(str), &d); err != nil {
			return err
		}
		if v, ok := d["namespaceName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.NamespaceName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.NamespaceName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.NamespaceName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.NamespaceName)
				}
			}
		}
		if v, ok := d["dashboardName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.DashboardName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.DashboardName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.DashboardName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.DashboardName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.DashboardName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.DashboardName)
				}
			}
		}
		if v, ok := d["displayName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.DisplayName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.DisplayName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.DisplayName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.DisplayName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.DisplayName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.DisplayName)
				}
			}
		}
		if v, ok := d["description"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.Description = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.Description = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.Description = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.Description = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.Description = &strValue
				default:
					_ = json.Unmarshal(*v, &p.Description)
				}
			}
		}
		if v, ok := d["payload"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.Payload = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.Payload = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.Payload = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.Payload = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.Payload = &strValue
				default:
					_ = json.Unmarshal(*v, &p.Payload)
				}
			}
		}
	}
	return nil
}

func NewUpdateDashboardRequestFromJson(data string) (UpdateDashboardRequest, error) {
	req := UpdateDashboardRequest{}
	err := json.Unmarshal([]byte(data), &req)
	if err != nil {
		return UpdateDashboardRequest{}, err
	}
	return req, nil
}

func NewUpdateDashboardRequestFromDict(data map[string]interface{}) UpdateDashboardRequest {
	return UpdateDashboardRequest{
		NamespaceName: func() *string {
			v, ok := data["namespaceName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["namespaceName"])
		}(),
		DashboardName: func() *string {
			v, ok := data["dashboardName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["dashboardName"])
		}(),
		DisplayName: func() *string {
			v, ok := data["displayName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["displayName"])
		}(),
		Description: func() *string {
			v, ok := data["description"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["description"])
		}(),
		Payload: func() *string {
			v, ok := data["payload"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["payload"])
		}(),
	}
}

func (p UpdateDashboardRequest) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"namespaceName": p.NamespaceName,
		"dashboardName": p.DashboardName,
		"displayName":   p.DisplayName,
		"description":   p.Description,
		"payload":       p.Payload,
	}
}

func (p UpdateDashboardRequest) Pointer() *UpdateDashboardRequest {
	return &p
}

type DuplicateDashboardRequest struct {
	ContextStack  *string `json:"contextStack"`
	NamespaceName *string `json:"namespaceName"`
	DashboardName *string `json:"dashboardName"`
	DryRun        *bool   `json:"dryRun"`
}

func (p *DuplicateDashboardRequest) UnmarshalJSON(data []byte) error {
	str := string(data)
	if len(str) == 0 {
		*p = DuplicateDashboardRequest{}
		return nil
	}
	if str[0] == '"' {
		var strVal string
		err := json.Unmarshal(data, &strVal)
		if err != nil {
			return err
		}
		str = strVal
	}
	if str == "null" {
		*p = DuplicateDashboardRequest{}
	} else {
		*p = DuplicateDashboardRequest{}
		d := map[string]*json.RawMessage{}
		if err := json.Unmarshal([]byte(str), &d); err != nil {
			return err
		}
		if v, ok := d["namespaceName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.NamespaceName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.NamespaceName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.NamespaceName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.NamespaceName)
				}
			}
		}
		if v, ok := d["dashboardName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.DashboardName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.DashboardName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.DashboardName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.DashboardName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.DashboardName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.DashboardName)
				}
			}
		}
	}
	return nil
}

func NewDuplicateDashboardRequestFromJson(data string) (DuplicateDashboardRequest, error) {
	req := DuplicateDashboardRequest{}
	err := json.Unmarshal([]byte(data), &req)
	if err != nil {
		return DuplicateDashboardRequest{}, err
	}
	return req, nil
}

func NewDuplicateDashboardRequestFromDict(data map[string]interface{}) DuplicateDashboardRequest {
	return DuplicateDashboardRequest{
		NamespaceName: func() *string {
			v, ok := data["namespaceName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["namespaceName"])
		}(),
		DashboardName: func() *string {
			v, ok := data["dashboardName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["dashboardName"])
		}(),
	}
}

func (p DuplicateDashboardRequest) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"namespaceName": p.NamespaceName,
		"dashboardName": p.DashboardName,
	}
}

func (p DuplicateDashboardRequest) Pointer() *DuplicateDashboardRequest {
	return &p
}

type DeleteDashboardRequest struct {
	ContextStack  *string `json:"contextStack"`
	NamespaceName *string `json:"namespaceName"`
	DashboardName *string `json:"dashboardName"`
	DryRun        *bool   `json:"dryRun"`
}

func (p *DeleteDashboardRequest) UnmarshalJSON(data []byte) error {
	str := string(data)
	if len(str) == 0 {
		*p = DeleteDashboardRequest{}
		return nil
	}
	if str[0] == '"' {
		var strVal string
		err := json.Unmarshal(data, &strVal)
		if err != nil {
			return err
		}
		str = strVal
	}
	if str == "null" {
		*p = DeleteDashboardRequest{}
	} else {
		*p = DeleteDashboardRequest{}
		d := map[string]*json.RawMessage{}
		if err := json.Unmarshal([]byte(str), &d); err != nil {
			return err
		}
		if v, ok := d["namespaceName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.NamespaceName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.NamespaceName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.NamespaceName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.NamespaceName)
				}
			}
		}
		if v, ok := d["dashboardName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.DashboardName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.DashboardName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.DashboardName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.DashboardName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.DashboardName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.DashboardName)
				}
			}
		}
	}
	return nil
}

func NewDeleteDashboardRequestFromJson(data string) (DeleteDashboardRequest, error) {
	req := DeleteDashboardRequest{}
	err := json.Unmarshal([]byte(data), &req)
	if err != nil {
		return DeleteDashboardRequest{}, err
	}
	return req, nil
}

func NewDeleteDashboardRequestFromDict(data map[string]interface{}) DeleteDashboardRequest {
	return DeleteDashboardRequest{
		NamespaceName: func() *string {
			v, ok := data["namespaceName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["namespaceName"])
		}(),
		DashboardName: func() *string {
			v, ok := data["dashboardName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["dashboardName"])
		}(),
	}
}

func (p DeleteDashboardRequest) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"namespaceName": p.NamespaceName,
		"dashboardName": p.DashboardName,
	}
}

func (p DeleteDashboardRequest) Pointer() *DeleteDashboardRequest {
	return &p
}

type QueryLogRequest struct {
	ContextStack  *string `json:"contextStack"`
	NamespaceName *string `json:"namespaceName"`
	Begin         *int64  `json:"begin"`
	End           *int64  `json:"end"`
	Query         *string `json:"query"`
	PageToken     *string `json:"pageToken"`
	Limit         *int32  `json:"limit"`
	DryRun        *bool   `json:"dryRun"`
}

func (p *QueryLogRequest) UnmarshalJSON(data []byte) error {
	str := string(data)
	if len(str) == 0 {
		*p = QueryLogRequest{}
		return nil
	}
	if str[0] == '"' {
		var strVal string
		err := json.Unmarshal(data, &strVal)
		if err != nil {
			return err
		}
		str = strVal
	}
	if str == "null" {
		*p = QueryLogRequest{}
	} else {
		*p = QueryLogRequest{}
		d := map[string]*json.RawMessage{}
		if err := json.Unmarshal([]byte(str), &d); err != nil {
			return err
		}
		if v, ok := d["namespaceName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.NamespaceName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.NamespaceName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.NamespaceName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.NamespaceName)
				}
			}
		}
		if v, ok := d["begin"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Begin)
		}
		if v, ok := d["end"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.End)
		}
		if v, ok := d["query"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.Query = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.Query = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.Query = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.Query = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.Query = &strValue
				default:
					_ = json.Unmarshal(*v, &p.Query)
				}
			}
		}
		if v, ok := d["pageToken"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.PageToken = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.PageToken = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.PageToken = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.PageToken = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.PageToken = &strValue
				default:
					_ = json.Unmarshal(*v, &p.PageToken)
				}
			}
		}
		if v, ok := d["limit"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Limit)
		}
	}
	return nil
}

func NewQueryLogRequestFromJson(data string) (QueryLogRequest, error) {
	req := QueryLogRequest{}
	err := json.Unmarshal([]byte(data), &req)
	if err != nil {
		return QueryLogRequest{}, err
	}
	return req, nil
}

func NewQueryLogRequestFromDict(data map[string]interface{}) QueryLogRequest {
	return QueryLogRequest{
		NamespaceName: func() *string {
			v, ok := data["namespaceName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["namespaceName"])
		}(),
		Begin: func() *int64 {
			v, ok := data["begin"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["begin"])
		}(),
		End: func() *int64 {
			v, ok := data["end"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["end"])
		}(),
		Query: func() *string {
			v, ok := data["query"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["query"])
		}(),
		PageToken: func() *string {
			v, ok := data["pageToken"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["pageToken"])
		}(),
		Limit: func() *int32 {
			v, ok := data["limit"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt32(data["limit"])
		}(),
	}
}

func (p QueryLogRequest) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"namespaceName": p.NamespaceName,
		"begin":         p.Begin,
		"end":           p.End,
		"query":         p.Query,
		"pageToken":     p.PageToken,
		"limit":         p.Limit,
	}
}

func (p QueryLogRequest) Pointer() *QueryLogRequest {
	return &p
}

type GetLogRequest struct {
	ContextStack  *string `json:"contextStack"`
	NamespaceName *string `json:"namespaceName"`
	LogRequestId  *string `json:"logRequestId"`
	Begin         *int64  `json:"begin"`
	End           *int64  `json:"end"`
	DryRun        *bool   `json:"dryRun"`
}

func (p *GetLogRequest) UnmarshalJSON(data []byte) error {
	str := string(data)
	if len(str) == 0 {
		*p = GetLogRequest{}
		return nil
	}
	if str[0] == '"' {
		var strVal string
		err := json.Unmarshal(data, &strVal)
		if err != nil {
			return err
		}
		str = strVal
	}
	if str == "null" {
		*p = GetLogRequest{}
	} else {
		*p = GetLogRequest{}
		d := map[string]*json.RawMessage{}
		if err := json.Unmarshal([]byte(str), &d); err != nil {
			return err
		}
		if v, ok := d["namespaceName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.NamespaceName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.NamespaceName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.NamespaceName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.NamespaceName)
				}
			}
		}
		if v, ok := d["logRequestId"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.LogRequestId = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.LogRequestId = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.LogRequestId = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.LogRequestId = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.LogRequestId = &strValue
				default:
					_ = json.Unmarshal(*v, &p.LogRequestId)
				}
			}
		}
		if v, ok := d["begin"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Begin)
		}
		if v, ok := d["end"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.End)
		}
	}
	return nil
}

func NewGetLogRequestFromJson(data string) (GetLogRequest, error) {
	req := GetLogRequest{}
	err := json.Unmarshal([]byte(data), &req)
	if err != nil {
		return GetLogRequest{}, err
	}
	return req, nil
}

func NewGetLogRequestFromDict(data map[string]interface{}) GetLogRequest {
	return GetLogRequest{
		NamespaceName: func() *string {
			v, ok := data["namespaceName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["namespaceName"])
		}(),
		LogRequestId: func() *string {
			v, ok := data["logRequestId"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["logRequestId"])
		}(),
		Begin: func() *int64 {
			v, ok := data["begin"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["begin"])
		}(),
		End: func() *int64 {
			v, ok := data["end"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["end"])
		}(),
	}
}

func (p GetLogRequest) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"namespaceName": p.NamespaceName,
		"logRequestId":  p.LogRequestId,
		"begin":         p.Begin,
		"end":           p.End,
	}
}

func (p GetLogRequest) Pointer() *GetLogRequest {
	return &p
}

type QueryFacetsRequest struct {
	ContextStack  *string `json:"contextStack"`
	NamespaceName *string `json:"namespaceName"`
	Begin         *int64  `json:"begin"`
	End           *int64  `json:"end"`
	Query         *string `json:"query"`
	DryRun        *bool   `json:"dryRun"`
}

func (p *QueryFacetsRequest) UnmarshalJSON(data []byte) error {
	str := string(data)
	if len(str) == 0 {
		*p = QueryFacetsRequest{}
		return nil
	}
	if str[0] == '"' {
		var strVal string
		err := json.Unmarshal(data, &strVal)
		if err != nil {
			return err
		}
		str = strVal
	}
	if str == "null" {
		*p = QueryFacetsRequest{}
	} else {
		*p = QueryFacetsRequest{}
		d := map[string]*json.RawMessage{}
		if err := json.Unmarshal([]byte(str), &d); err != nil {
			return err
		}
		if v, ok := d["namespaceName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.NamespaceName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.NamespaceName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.NamespaceName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.NamespaceName)
				}
			}
		}
		if v, ok := d["begin"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Begin)
		}
		if v, ok := d["end"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.End)
		}
		if v, ok := d["query"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.Query = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.Query = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.Query = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.Query = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.Query = &strValue
				default:
					_ = json.Unmarshal(*v, &p.Query)
				}
			}
		}
	}
	return nil
}

func NewQueryFacetsRequestFromJson(data string) (QueryFacetsRequest, error) {
	req := QueryFacetsRequest{}
	err := json.Unmarshal([]byte(data), &req)
	if err != nil {
		return QueryFacetsRequest{}, err
	}
	return req, nil
}

func NewQueryFacetsRequestFromDict(data map[string]interface{}) QueryFacetsRequest {
	return QueryFacetsRequest{
		NamespaceName: func() *string {
			v, ok := data["namespaceName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["namespaceName"])
		}(),
		Begin: func() *int64 {
			v, ok := data["begin"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["begin"])
		}(),
		End: func() *int64 {
			v, ok := data["end"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["end"])
		}(),
		Query: func() *string {
			v, ok := data["query"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["query"])
		}(),
	}
}

func (p QueryFacetsRequest) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"namespaceName": p.NamespaceName,
		"begin":         p.Begin,
		"end":           p.End,
		"query":         p.Query,
	}
}

func (p QueryFacetsRequest) Pointer() *QueryFacetsRequest {
	return &p
}

type QueryTimeseriesRequest struct {
	ContextStack  *string            `json:"contextStack"`
	NamespaceName *string            `json:"namespaceName"`
	Begin         *int64             `json:"begin"`
	End           *int64             `json:"end"`
	Query         *string            `json:"query"`
	GroupBy       []*string          `json:"groupBy"`
	Aggregation   *AggregationConfig `json:"aggregation"`
	Interval      *int32             `json:"interval"`
	SeriesLimit   *int32             `json:"seriesLimit"`
	PageToken     *string            `json:"pageToken"`
	Limit         *int32             `json:"limit"`
	DryRun        *bool              `json:"dryRun"`
}

func (p *QueryTimeseriesRequest) UnmarshalJSON(data []byte) error {
	str := string(data)
	if len(str) == 0 {
		*p = QueryTimeseriesRequest{}
		return nil
	}
	if str[0] == '"' {
		var strVal string
		err := json.Unmarshal(data, &strVal)
		if err != nil {
			return err
		}
		str = strVal
	}
	if str == "null" {
		*p = QueryTimeseriesRequest{}
	} else {
		*p = QueryTimeseriesRequest{}
		d := map[string]*json.RawMessage{}
		if err := json.Unmarshal([]byte(str), &d); err != nil {
			return err
		}
		if v, ok := d["namespaceName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.NamespaceName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.NamespaceName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.NamespaceName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.NamespaceName)
				}
			}
		}
		if v, ok := d["begin"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Begin)
		}
		if v, ok := d["end"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.End)
		}
		if v, ok := d["query"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.Query = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.Query = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.Query = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.Query = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.Query = &strValue
				default:
					_ = json.Unmarshal(*v, &p.Query)
				}
			}
		}
		if v, ok := d["groupBy"]; ok && v != nil {
			var v2 []interface{}
			if err := json.Unmarshal(*v, &v2); err == nil {
				l := make([]*string, len(v2))
				for i, v3 := range v2 {
					switch v4 := v3.(type) {
					case string:
						l[i] = &v4
					case float64:
						strValue := strconv.FormatFloat(v4, 'f', -1, 64)
						l[i] = &strValue
					case int:
						strValue := strconv.Itoa(v4)
						l[i] = &strValue
					case int32:
						strValue := strconv.Itoa(int(v4))
						l[i] = &strValue
					case int64:
						strValue := strconv.Itoa(int(v4))
						l[i] = &strValue
					default:
					}
				}
				p.GroupBy = l
			}
		}
		if v, ok := d["aggregation"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Aggregation)
		}
		if v, ok := d["interval"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Interval)
		}
		if v, ok := d["seriesLimit"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.SeriesLimit)
		}
		if v, ok := d["pageToken"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.PageToken = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.PageToken = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.PageToken = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.PageToken = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.PageToken = &strValue
				default:
					_ = json.Unmarshal(*v, &p.PageToken)
				}
			}
		}
		if v, ok := d["limit"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Limit)
		}
	}
	return nil
}

func NewQueryTimeseriesRequestFromJson(data string) (QueryTimeseriesRequest, error) {
	req := QueryTimeseriesRequest{}
	err := json.Unmarshal([]byte(data), &req)
	if err != nil {
		return QueryTimeseriesRequest{}, err
	}
	return req, nil
}

func NewQueryTimeseriesRequestFromDict(data map[string]interface{}) QueryTimeseriesRequest {
	return QueryTimeseriesRequest{
		NamespaceName: func() *string {
			v, ok := data["namespaceName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["namespaceName"])
		}(),
		Begin: func() *int64 {
			v, ok := data["begin"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["begin"])
		}(),
		End: func() *int64 {
			v, ok := data["end"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["end"])
		}(),
		Query: func() *string {
			v, ok := data["query"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["query"])
		}(),
		GroupBy: func() []*string {
			v, ok := data["groupBy"]
			if !ok || v == nil {
				return nil
			}
			return core.CastStrings(core.CastArray(v))
		}(),
		Aggregation: func() *AggregationConfig {
			v, ok := data["aggregation"]
			if !ok || v == nil {
				return nil
			}
			return NewAggregationConfigFromDict(core.CastMap(data["aggregation"])).Pointer()
		}(),
		Interval: func() *int32 {
			v, ok := data["interval"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt32(data["interval"])
		}(),
		SeriesLimit: func() *int32 {
			v, ok := data["seriesLimit"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt32(data["seriesLimit"])
		}(),
		PageToken: func() *string {
			v, ok := data["pageToken"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["pageToken"])
		}(),
		Limit: func() *int32 {
			v, ok := data["limit"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt32(data["limit"])
		}(),
	}
}

func (p QueryTimeseriesRequest) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"namespaceName": p.NamespaceName,
		"begin":         p.Begin,
		"end":           p.End,
		"query":         p.Query,
		"groupBy": core.CastStringsFromDict(
			p.GroupBy,
		),
		"aggregation": func() map[string]interface{} {
			if p.Aggregation == nil {
				return nil
			}
			return p.Aggregation.ToDict()
		}(),
		"interval":    p.Interval,
		"seriesLimit": p.SeriesLimit,
		"pageToken":   p.PageToken,
		"limit":       p.Limit,
	}
}

func (p QueryTimeseriesRequest) Pointer() *QueryTimeseriesRequest {
	return &p
}

type GetTraceRequest struct {
	ContextStack  *string `json:"contextStack"`
	NamespaceName *string `json:"namespaceName"`
	TraceId       *string `json:"traceId"`
	Begin         *int64  `json:"begin"`
	End           *int64  `json:"end"`
	DryRun        *bool   `json:"dryRun"`
}

func (p *GetTraceRequest) UnmarshalJSON(data []byte) error {
	str := string(data)
	if len(str) == 0 {
		*p = GetTraceRequest{}
		return nil
	}
	if str[0] == '"' {
		var strVal string
		err := json.Unmarshal(data, &strVal)
		if err != nil {
			return err
		}
		str = strVal
	}
	if str == "null" {
		*p = GetTraceRequest{}
	} else {
		*p = GetTraceRequest{}
		d := map[string]*json.RawMessage{}
		if err := json.Unmarshal([]byte(str), &d); err != nil {
			return err
		}
		if v, ok := d["namespaceName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.NamespaceName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.NamespaceName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.NamespaceName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.NamespaceName)
				}
			}
		}
		if v, ok := d["traceId"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.TraceId = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.TraceId = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.TraceId = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.TraceId = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.TraceId = &strValue
				default:
					_ = json.Unmarshal(*v, &p.TraceId)
				}
			}
		}
		if v, ok := d["begin"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Begin)
		}
		if v, ok := d["end"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.End)
		}
	}
	return nil
}

func NewGetTraceRequestFromJson(data string) (GetTraceRequest, error) {
	req := GetTraceRequest{}
	err := json.Unmarshal([]byte(data), &req)
	if err != nil {
		return GetTraceRequest{}, err
	}
	return req, nil
}

func NewGetTraceRequestFromDict(data map[string]interface{}) GetTraceRequest {
	return GetTraceRequest{
		NamespaceName: func() *string {
			v, ok := data["namespaceName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["namespaceName"])
		}(),
		TraceId: func() *string {
			v, ok := data["traceId"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["traceId"])
		}(),
		Begin: func() *int64 {
			v, ok := data["begin"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["begin"])
		}(),
		End: func() *int64 {
			v, ok := data["end"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["end"])
		}(),
	}
}

func (p GetTraceRequest) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"namespaceName": p.NamespaceName,
		"traceId":       p.TraceId,
		"begin":         p.Begin,
		"end":           p.End,
	}
}

func (p GetTraceRequest) Pointer() *GetTraceRequest {
	return &p
}

type QueryMetricsTimeseriesRequest struct {
	ContextStack  *string             `json:"contextStack"`
	NamespaceName *string             `json:"namespaceName"`
	Begin         *int64              `json:"begin"`
	End           *int64              `json:"end"`
	Query         *string             `json:"query"`
	GroupBy       []*string           `json:"groupBy"`
	Aggregations  []AggregationConfig `json:"aggregations"`
	Interval      *int32              `json:"interval"`
	SeriesLimit   *int32              `json:"seriesLimit"`
	OrderKey      *string             `json:"orderKey"`
	OrderBy       *string             `json:"orderBy"`
	DryRun        *bool               `json:"dryRun"`
}

func (p *QueryMetricsTimeseriesRequest) UnmarshalJSON(data []byte) error {
	str := string(data)
	if len(str) == 0 {
		*p = QueryMetricsTimeseriesRequest{}
		return nil
	}
	if str[0] == '"' {
		var strVal string
		err := json.Unmarshal(data, &strVal)
		if err != nil {
			return err
		}
		str = strVal
	}
	if str == "null" {
		*p = QueryMetricsTimeseriesRequest{}
	} else {
		*p = QueryMetricsTimeseriesRequest{}
		d := map[string]*json.RawMessage{}
		if err := json.Unmarshal([]byte(str), &d); err != nil {
			return err
		}
		if v, ok := d["namespaceName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.NamespaceName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.NamespaceName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.NamespaceName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.NamespaceName)
				}
			}
		}
		if v, ok := d["begin"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Begin)
		}
		if v, ok := d["end"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.End)
		}
		if v, ok := d["query"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.Query = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.Query = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.Query = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.Query = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.Query = &strValue
				default:
					_ = json.Unmarshal(*v, &p.Query)
				}
			}
		}
		if v, ok := d["groupBy"]; ok && v != nil {
			var v2 []interface{}
			if err := json.Unmarshal(*v, &v2); err == nil {
				l := make([]*string, len(v2))
				for i, v3 := range v2 {
					switch v4 := v3.(type) {
					case string:
						l[i] = &v4
					case float64:
						strValue := strconv.FormatFloat(v4, 'f', -1, 64)
						l[i] = &strValue
					case int:
						strValue := strconv.Itoa(v4)
						l[i] = &strValue
					case int32:
						strValue := strconv.Itoa(int(v4))
						l[i] = &strValue
					case int64:
						strValue := strconv.Itoa(int(v4))
						l[i] = &strValue
					default:
					}
				}
				p.GroupBy = l
			}
		}
		if v, ok := d["aggregations"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Aggregations)
		}
		if v, ok := d["interval"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Interval)
		}
		if v, ok := d["seriesLimit"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.SeriesLimit)
		}
		if v, ok := d["orderKey"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.OrderKey = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.OrderKey = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.OrderKey = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.OrderKey = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.OrderKey = &strValue
				default:
					_ = json.Unmarshal(*v, &p.OrderKey)
				}
			}
		}
		if v, ok := d["orderBy"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.OrderBy = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.OrderBy = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.OrderBy = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.OrderBy = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.OrderBy = &strValue
				default:
					_ = json.Unmarshal(*v, &p.OrderBy)
				}
			}
		}
	}
	return nil
}

func NewQueryMetricsTimeseriesRequestFromJson(data string) (QueryMetricsTimeseriesRequest, error) {
	req := QueryMetricsTimeseriesRequest{}
	err := json.Unmarshal([]byte(data), &req)
	if err != nil {
		return QueryMetricsTimeseriesRequest{}, err
	}
	return req, nil
}

func NewQueryMetricsTimeseriesRequestFromDict(data map[string]interface{}) QueryMetricsTimeseriesRequest {
	return QueryMetricsTimeseriesRequest{
		NamespaceName: func() *string {
			v, ok := data["namespaceName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["namespaceName"])
		}(),
		Begin: func() *int64 {
			v, ok := data["begin"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["begin"])
		}(),
		End: func() *int64 {
			v, ok := data["end"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["end"])
		}(),
		Query: func() *string {
			v, ok := data["query"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["query"])
		}(),
		GroupBy: func() []*string {
			v, ok := data["groupBy"]
			if !ok || v == nil {
				return nil
			}
			return core.CastStrings(core.CastArray(v))
		}(),
		Aggregations: func() []AggregationConfig {
			if data["aggregations"] == nil {
				return nil
			}
			return CastAggregationConfigs(core.CastArray(data["aggregations"]))
		}(),
		Interval: func() *int32 {
			v, ok := data["interval"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt32(data["interval"])
		}(),
		SeriesLimit: func() *int32 {
			v, ok := data["seriesLimit"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt32(data["seriesLimit"])
		}(),
		OrderKey: func() *string {
			v, ok := data["orderKey"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["orderKey"])
		}(),
		OrderBy: func() *string {
			v, ok := data["orderBy"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["orderBy"])
		}(),
	}
}

func (p QueryMetricsTimeseriesRequest) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"namespaceName": p.NamespaceName,
		"begin":         p.Begin,
		"end":           p.End,
		"query":         p.Query,
		"groupBy": core.CastStringsFromDict(
			p.GroupBy,
		),
		"aggregations": CastAggregationConfigsFromDict(
			p.Aggregations,
		),
		"interval":    p.Interval,
		"seriesLimit": p.SeriesLimit,
		"orderKey":    p.OrderKey,
		"orderBy":     p.OrderBy,
	}
}

func (p QueryMetricsTimeseriesRequest) Pointer() *QueryMetricsTimeseriesRequest {
	return &p
}

type DescribeMetricsRequest struct {
	ContextStack  *string `json:"contextStack"`
	NamespaceName *string `json:"namespaceName"`
	NamePrefix    *string `json:"namePrefix"`
	PageToken     *string `json:"pageToken"`
	Limit         *int32  `json:"limit"`
	DryRun        *bool   `json:"dryRun"`
}

func (p *DescribeMetricsRequest) UnmarshalJSON(data []byte) error {
	str := string(data)
	if len(str) == 0 {
		*p = DescribeMetricsRequest{}
		return nil
	}
	if str[0] == '"' {
		var strVal string
		err := json.Unmarshal(data, &strVal)
		if err != nil {
			return err
		}
		str = strVal
	}
	if str == "null" {
		*p = DescribeMetricsRequest{}
	} else {
		*p = DescribeMetricsRequest{}
		d := map[string]*json.RawMessage{}
		if err := json.Unmarshal([]byte(str), &d); err != nil {
			return err
		}
		if v, ok := d["namespaceName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.NamespaceName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.NamespaceName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.NamespaceName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.NamespaceName)
				}
			}
		}
		if v, ok := d["namePrefix"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.NamePrefix = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.NamePrefix = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.NamePrefix = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.NamePrefix = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.NamePrefix = &strValue
				default:
					_ = json.Unmarshal(*v, &p.NamePrefix)
				}
			}
		}
		if v, ok := d["pageToken"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.PageToken = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.PageToken = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.PageToken = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.PageToken = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.PageToken = &strValue
				default:
					_ = json.Unmarshal(*v, &p.PageToken)
				}
			}
		}
		if v, ok := d["limit"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Limit)
		}
	}
	return nil
}

func NewDescribeMetricsRequestFromJson(data string) (DescribeMetricsRequest, error) {
	req := DescribeMetricsRequest{}
	err := json.Unmarshal([]byte(data), &req)
	if err != nil {
		return DescribeMetricsRequest{}, err
	}
	return req, nil
}

func NewDescribeMetricsRequestFromDict(data map[string]interface{}) DescribeMetricsRequest {
	return DescribeMetricsRequest{
		NamespaceName: func() *string {
			v, ok := data["namespaceName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["namespaceName"])
		}(),
		NamePrefix: func() *string {
			v, ok := data["namePrefix"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["namePrefix"])
		}(),
		PageToken: func() *string {
			v, ok := data["pageToken"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["pageToken"])
		}(),
		Limit: func() *int32 {
			v, ok := data["limit"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt32(data["limit"])
		}(),
	}
}

func (p DescribeMetricsRequest) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"namespaceName": p.NamespaceName,
		"namePrefix":    p.NamePrefix,
		"pageToken":     p.PageToken,
		"limit":         p.Limit,
	}
}

func (p DescribeMetricsRequest) Pointer() *DescribeMetricsRequest {
	return &p
}

type DescribeLabelValuesRequest struct {
	ContextStack    *string `json:"contextStack"`
	NamespaceName   *string `json:"namespaceName"`
	MetricName      *string `json:"metricName"`
	LabelNamePrefix *string `json:"labelNamePrefix"`
	PageToken       *string `json:"pageToken"`
	Limit           *int32  `json:"limit"`
	DryRun          *bool   `json:"dryRun"`
}

func (p *DescribeLabelValuesRequest) UnmarshalJSON(data []byte) error {
	str := string(data)
	if len(str) == 0 {
		*p = DescribeLabelValuesRequest{}
		return nil
	}
	if str[0] == '"' {
		var strVal string
		err := json.Unmarshal(data, &strVal)
		if err != nil {
			return err
		}
		str = strVal
	}
	if str == "null" {
		*p = DescribeLabelValuesRequest{}
	} else {
		*p = DescribeLabelValuesRequest{}
		d := map[string]*json.RawMessage{}
		if err := json.Unmarshal([]byte(str), &d); err != nil {
			return err
		}
		if v, ok := d["namespaceName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.NamespaceName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.NamespaceName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.NamespaceName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.NamespaceName)
				}
			}
		}
		if v, ok := d["metricName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.MetricName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.MetricName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.MetricName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.MetricName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.MetricName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.MetricName)
				}
			}
		}
		if v, ok := d["labelNamePrefix"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.LabelNamePrefix = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.LabelNamePrefix = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.LabelNamePrefix = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.LabelNamePrefix = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.LabelNamePrefix = &strValue
				default:
					_ = json.Unmarshal(*v, &p.LabelNamePrefix)
				}
			}
		}
		if v, ok := d["pageToken"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.PageToken = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.PageToken = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.PageToken = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.PageToken = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.PageToken = &strValue
				default:
					_ = json.Unmarshal(*v, &p.PageToken)
				}
			}
		}
		if v, ok := d["limit"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Limit)
		}
	}
	return nil
}

func NewDescribeLabelValuesRequestFromJson(data string) (DescribeLabelValuesRequest, error) {
	req := DescribeLabelValuesRequest{}
	err := json.Unmarshal([]byte(data), &req)
	if err != nil {
		return DescribeLabelValuesRequest{}, err
	}
	return req, nil
}

func NewDescribeLabelValuesRequestFromDict(data map[string]interface{}) DescribeLabelValuesRequest {
	return DescribeLabelValuesRequest{
		NamespaceName: func() *string {
			v, ok := data["namespaceName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["namespaceName"])
		}(),
		MetricName: func() *string {
			v, ok := data["metricName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["metricName"])
		}(),
		LabelNamePrefix: func() *string {
			v, ok := data["labelNamePrefix"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["labelNamePrefix"])
		}(),
		PageToken: func() *string {
			v, ok := data["pageToken"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["pageToken"])
		}(),
		Limit: func() *int32 {
			v, ok := data["limit"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt32(data["limit"])
		}(),
	}
}

func (p DescribeLabelValuesRequest) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"namespaceName":   p.NamespaceName,
		"metricName":      p.MetricName,
		"labelNamePrefix": p.LabelNamePrefix,
		"pageToken":       p.PageToken,
		"limit":           p.Limit,
	}
}

func (p DescribeLabelValuesRequest) Pointer() *DescribeLabelValuesRequest {
	return &p
}

type QueryResourceFlowRequest struct {
	ContextStack      *string `json:"contextStack"`
	NamespaceName     *string `json:"namespaceName"`
	Begin             *int64  `json:"begin"`
	End               *int64  `json:"end"`
	PivotType         *string `json:"pivotType"`
	PivotKey          *string `json:"pivotKey"`
	MaxNodesPerColumn *int32  `json:"maxNodesPerColumn"`
	DryRun            *bool   `json:"dryRun"`
}

func (p *QueryResourceFlowRequest) UnmarshalJSON(data []byte) error {
	str := string(data)
	if len(str) == 0 {
		*p = QueryResourceFlowRequest{}
		return nil
	}
	if str[0] == '"' {
		var strVal string
		err := json.Unmarshal(data, &strVal)
		if err != nil {
			return err
		}
		str = strVal
	}
	if str == "null" {
		*p = QueryResourceFlowRequest{}
	} else {
		*p = QueryResourceFlowRequest{}
		d := map[string]*json.RawMessage{}
		if err := json.Unmarshal([]byte(str), &d); err != nil {
			return err
		}
		if v, ok := d["namespaceName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.NamespaceName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.NamespaceName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.NamespaceName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.NamespaceName)
				}
			}
		}
		if v, ok := d["begin"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Begin)
		}
		if v, ok := d["end"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.End)
		}
		if v, ok := d["pivotType"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.PivotType = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.PivotType = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.PivotType = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.PivotType = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.PivotType = &strValue
				default:
					_ = json.Unmarshal(*v, &p.PivotType)
				}
			}
		}
		if v, ok := d["pivotKey"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.PivotKey = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.PivotKey = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.PivotKey = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.PivotKey = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.PivotKey = &strValue
				default:
					_ = json.Unmarshal(*v, &p.PivotKey)
				}
			}
		}
		if v, ok := d["maxNodesPerColumn"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.MaxNodesPerColumn)
		}
	}
	return nil
}

func NewQueryResourceFlowRequestFromJson(data string) (QueryResourceFlowRequest, error) {
	req := QueryResourceFlowRequest{}
	err := json.Unmarshal([]byte(data), &req)
	if err != nil {
		return QueryResourceFlowRequest{}, err
	}
	return req, nil
}

func NewQueryResourceFlowRequestFromDict(data map[string]interface{}) QueryResourceFlowRequest {
	return QueryResourceFlowRequest{
		NamespaceName: func() *string {
			v, ok := data["namespaceName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["namespaceName"])
		}(),
		Begin: func() *int64 {
			v, ok := data["begin"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["begin"])
		}(),
		End: func() *int64 {
			v, ok := data["end"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["end"])
		}(),
		PivotType: func() *string {
			v, ok := data["pivotType"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["pivotType"])
		}(),
		PivotKey: func() *string {
			v, ok := data["pivotKey"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["pivotKey"])
		}(),
		MaxNodesPerColumn: func() *int32 {
			v, ok := data["maxNodesPerColumn"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt32(data["maxNodesPerColumn"])
		}(),
	}
}

func (p QueryResourceFlowRequest) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"namespaceName":     p.NamespaceName,
		"begin":             p.Begin,
		"end":               p.End,
		"pivotType":         p.PivotType,
		"pivotKey":          p.PivotKey,
		"maxNodesPerColumn": p.MaxNodesPerColumn,
	}
}

func (p QueryResourceFlowRequest) Pointer() *QueryResourceFlowRequest {
	return &p
}

type DescribeResourceFlowPivotsRequest struct {
	ContextStack  *string `json:"contextStack"`
	NamespaceName *string `json:"namespaceName"`
	Begin         *int64  `json:"begin"`
	End           *int64  `json:"end"`
	DryRun        *bool   `json:"dryRun"`
}

func (p *DescribeResourceFlowPivotsRequest) UnmarshalJSON(data []byte) error {
	str := string(data)
	if len(str) == 0 {
		*p = DescribeResourceFlowPivotsRequest{}
		return nil
	}
	if str[0] == '"' {
		var strVal string
		err := json.Unmarshal(data, &strVal)
		if err != nil {
			return err
		}
		str = strVal
	}
	if str == "null" {
		*p = DescribeResourceFlowPivotsRequest{}
	} else {
		*p = DescribeResourceFlowPivotsRequest{}
		d := map[string]*json.RawMessage{}
		if err := json.Unmarshal([]byte(str), &d); err != nil {
			return err
		}
		if v, ok := d["namespaceName"]; ok && v != nil {
			var temp interface{}
			if err := json.Unmarshal(*v, &temp); err == nil {
				switch v2 := temp.(type) {
				case string:
					p.NamespaceName = &v2
				case float64:
					strValue := strconv.FormatFloat(v2, 'f', -1, 64)
					p.NamespaceName = &strValue
				case int:
					strValue := strconv.Itoa(v2)
					p.NamespaceName = &strValue
				case int32:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				case int64:
					strValue := strconv.Itoa(int(v2))
					p.NamespaceName = &strValue
				default:
					_ = json.Unmarshal(*v, &p.NamespaceName)
				}
			}
		}
		if v, ok := d["begin"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.Begin)
		}
		if v, ok := d["end"]; ok && v != nil {
			_ = json.Unmarshal(*v, &p.End)
		}
	}
	return nil
}

func NewDescribeResourceFlowPivotsRequestFromJson(data string) (DescribeResourceFlowPivotsRequest, error) {
	req := DescribeResourceFlowPivotsRequest{}
	err := json.Unmarshal([]byte(data), &req)
	if err != nil {
		return DescribeResourceFlowPivotsRequest{}, err
	}
	return req, nil
}

func NewDescribeResourceFlowPivotsRequestFromDict(data map[string]interface{}) DescribeResourceFlowPivotsRequest {
	return DescribeResourceFlowPivotsRequest{
		NamespaceName: func() *string {
			v, ok := data["namespaceName"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["namespaceName"])
		}(),
		Begin: func() *int64 {
			v, ok := data["begin"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["begin"])
		}(),
		End: func() *int64 {
			v, ok := data["end"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["end"])
		}(),
	}
}

func (p DescribeResourceFlowPivotsRequest) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"namespaceName": p.NamespaceName,
		"begin":         p.Begin,
		"end":           p.End,
	}
}

func (p DescribeResourceFlowPivotsRequest) Pointer() *DescribeResourceFlowPivotsRequest {
	return &p
}

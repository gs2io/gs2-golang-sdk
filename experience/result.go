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

package experience

import (
	"encoding/json"

	"github.com/gs2io/gs2-golang-sdk/core"
)

type DescribeNamespacesResult struct {
	Items         []Namespace          `json:"items"`
	NextPageToken *string              `json:"nextPageToken"`
	Metadata      *core.ResultMetadata `json:"metadata"`
}

type DescribeNamespacesAsyncResult struct {
	result *DescribeNamespacesResult
	err    error
}

func NewDescribeNamespacesResultFromJson(data string) DescribeNamespacesResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewDescribeNamespacesResultFromDict(dict)
}

func NewDescribeNamespacesResultFromDict(data map[string]interface{}) DescribeNamespacesResult {
	return DescribeNamespacesResult{
		Items: func() []Namespace {
			if data["items"] == nil {
				return nil
			}
			return CastNamespaces(core.CastArray(data["items"]))
		}(),
		NextPageToken: func() *string {
			v, ok := data["nextPageToken"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["nextPageToken"])
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p DescribeNamespacesResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"items": CastNamespacesFromDict(
			p.Items,
		),
		"nextPageToken": p.NextPageToken,
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p DescribeNamespacesResult) Pointer() *DescribeNamespacesResult {
	return &p
}

type CreateNamespaceResult struct {
	Item     *Namespace           `json:"item"`
	Metadata *core.ResultMetadata `json:"metadata"`
}

type CreateNamespaceAsyncResult struct {
	result *CreateNamespaceResult
	err    error
}

func NewCreateNamespaceResultFromJson(data string) CreateNamespaceResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewCreateNamespaceResultFromDict(dict)
}

func NewCreateNamespaceResultFromDict(data map[string]interface{}) CreateNamespaceResult {
	return CreateNamespaceResult{
		Item: func() *Namespace {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewNamespaceFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p CreateNamespaceResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p CreateNamespaceResult) Pointer() *CreateNamespaceResult {
	return &p
}

type GetNamespaceStatusResult struct {
	Status   *string              `json:"status"`
	Metadata *core.ResultMetadata `json:"metadata"`
}

type GetNamespaceStatusAsyncResult struct {
	result *GetNamespaceStatusResult
	err    error
}

func NewGetNamespaceStatusResultFromJson(data string) GetNamespaceStatusResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewGetNamespaceStatusResultFromDict(dict)
}

func NewGetNamespaceStatusResultFromDict(data map[string]interface{}) GetNamespaceStatusResult {
	return GetNamespaceStatusResult{
		Status: func() *string {
			v, ok := data["status"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["status"])
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p GetNamespaceStatusResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"status": p.Status,
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p GetNamespaceStatusResult) Pointer() *GetNamespaceStatusResult {
	return &p
}

type GetNamespaceResult struct {
	Item     *Namespace           `json:"item"`
	Metadata *core.ResultMetadata `json:"metadata"`
}

type GetNamespaceAsyncResult struct {
	result *GetNamespaceResult
	err    error
}

func NewGetNamespaceResultFromJson(data string) GetNamespaceResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewGetNamespaceResultFromDict(dict)
}

func NewGetNamespaceResultFromDict(data map[string]interface{}) GetNamespaceResult {
	return GetNamespaceResult{
		Item: func() *Namespace {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewNamespaceFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p GetNamespaceResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p GetNamespaceResult) Pointer() *GetNamespaceResult {
	return &p
}

type UpdateNamespaceResult struct {
	Item     *Namespace           `json:"item"`
	Metadata *core.ResultMetadata `json:"metadata"`
}

type UpdateNamespaceAsyncResult struct {
	result *UpdateNamespaceResult
	err    error
}

func NewUpdateNamespaceResultFromJson(data string) UpdateNamespaceResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewUpdateNamespaceResultFromDict(dict)
}

func NewUpdateNamespaceResultFromDict(data map[string]interface{}) UpdateNamespaceResult {
	return UpdateNamespaceResult{
		Item: func() *Namespace {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewNamespaceFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p UpdateNamespaceResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p UpdateNamespaceResult) Pointer() *UpdateNamespaceResult {
	return &p
}

type DeleteNamespaceResult struct {
	Item     *Namespace           `json:"item"`
	Metadata *core.ResultMetadata `json:"metadata"`
}

type DeleteNamespaceAsyncResult struct {
	result *DeleteNamespaceResult
	err    error
}

func NewDeleteNamespaceResultFromJson(data string) DeleteNamespaceResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewDeleteNamespaceResultFromDict(dict)
}

func NewDeleteNamespaceResultFromDict(data map[string]interface{}) DeleteNamespaceResult {
	return DeleteNamespaceResult{
		Item: func() *Namespace {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewNamespaceFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p DeleteNamespaceResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p DeleteNamespaceResult) Pointer() *DeleteNamespaceResult {
	return &p
}

type GetServiceVersionResult struct {
	Item     *string              `json:"item"`
	Metadata *core.ResultMetadata `json:"metadata"`
}

type GetServiceVersionAsyncResult struct {
	result *GetServiceVersionResult
	err    error
}

func NewGetServiceVersionResultFromJson(data string) GetServiceVersionResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewGetServiceVersionResultFromDict(dict)
}

func NewGetServiceVersionResultFromDict(data map[string]interface{}) GetServiceVersionResult {
	return GetServiceVersionResult{
		Item: func() *string {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["item"])
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p GetServiceVersionResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": p.Item,
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p GetServiceVersionResult) Pointer() *GetServiceVersionResult {
	return &p
}

type DumpUserDataByUserIdResult struct {
	Metadata *core.ResultMetadata `json:"metadata"`
}

type DumpUserDataByUserIdAsyncResult struct {
	result *DumpUserDataByUserIdResult
	err    error
}

func NewDumpUserDataByUserIdResultFromJson(data string) DumpUserDataByUserIdResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewDumpUserDataByUserIdResultFromDict(dict)
}

func NewDumpUserDataByUserIdResultFromDict(data map[string]interface{}) DumpUserDataByUserIdResult {
	return DumpUserDataByUserIdResult{
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p DumpUserDataByUserIdResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p DumpUserDataByUserIdResult) Pointer() *DumpUserDataByUserIdResult {
	return &p
}

type CheckDumpUserDataByUserIdResult struct {
	Url      *string              `json:"url"`
	Metadata *core.ResultMetadata `json:"metadata"`
}

type CheckDumpUserDataByUserIdAsyncResult struct {
	result *CheckDumpUserDataByUserIdResult
	err    error
}

func NewCheckDumpUserDataByUserIdResultFromJson(data string) CheckDumpUserDataByUserIdResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewCheckDumpUserDataByUserIdResultFromDict(dict)
}

func NewCheckDumpUserDataByUserIdResultFromDict(data map[string]interface{}) CheckDumpUserDataByUserIdResult {
	return CheckDumpUserDataByUserIdResult{
		Url: func() *string {
			v, ok := data["url"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["url"])
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p CheckDumpUserDataByUserIdResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"url": p.Url,
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p CheckDumpUserDataByUserIdResult) Pointer() *CheckDumpUserDataByUserIdResult {
	return &p
}

type CleanUserDataByUserIdResult struct {
	Metadata *core.ResultMetadata `json:"metadata"`
}

type CleanUserDataByUserIdAsyncResult struct {
	result *CleanUserDataByUserIdResult
	err    error
}

func NewCleanUserDataByUserIdResultFromJson(data string) CleanUserDataByUserIdResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewCleanUserDataByUserIdResultFromDict(dict)
}

func NewCleanUserDataByUserIdResultFromDict(data map[string]interface{}) CleanUserDataByUserIdResult {
	return CleanUserDataByUserIdResult{
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p CleanUserDataByUserIdResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p CleanUserDataByUserIdResult) Pointer() *CleanUserDataByUserIdResult {
	return &p
}

type CheckCleanUserDataByUserIdResult struct {
	Metadata *core.ResultMetadata `json:"metadata"`
}

type CheckCleanUserDataByUserIdAsyncResult struct {
	result *CheckCleanUserDataByUserIdResult
	err    error
}

func NewCheckCleanUserDataByUserIdResultFromJson(data string) CheckCleanUserDataByUserIdResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewCheckCleanUserDataByUserIdResultFromDict(dict)
}

func NewCheckCleanUserDataByUserIdResultFromDict(data map[string]interface{}) CheckCleanUserDataByUserIdResult {
	return CheckCleanUserDataByUserIdResult{
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p CheckCleanUserDataByUserIdResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p CheckCleanUserDataByUserIdResult) Pointer() *CheckCleanUserDataByUserIdResult {
	return &p
}

type PrepareImportUserDataByUserIdResult struct {
	UploadToken *string              `json:"uploadToken"`
	UploadUrl   *string              `json:"uploadUrl"`
	Metadata    *core.ResultMetadata `json:"metadata"`
}

type PrepareImportUserDataByUserIdAsyncResult struct {
	result *PrepareImportUserDataByUserIdResult
	err    error
}

func NewPrepareImportUserDataByUserIdResultFromJson(data string) PrepareImportUserDataByUserIdResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewPrepareImportUserDataByUserIdResultFromDict(dict)
}

func NewPrepareImportUserDataByUserIdResultFromDict(data map[string]interface{}) PrepareImportUserDataByUserIdResult {
	return PrepareImportUserDataByUserIdResult{
		UploadToken: func() *string {
			v, ok := data["uploadToken"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["uploadToken"])
		}(),
		UploadUrl: func() *string {
			v, ok := data["uploadUrl"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["uploadUrl"])
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p PrepareImportUserDataByUserIdResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"uploadToken": p.UploadToken,
		"uploadUrl":   p.UploadUrl,
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p PrepareImportUserDataByUserIdResult) Pointer() *PrepareImportUserDataByUserIdResult {
	return &p
}

type ImportUserDataByUserIdResult struct {
	Metadata *core.ResultMetadata `json:"metadata"`
}

type ImportUserDataByUserIdAsyncResult struct {
	result *ImportUserDataByUserIdResult
	err    error
}

func NewImportUserDataByUserIdResultFromJson(data string) ImportUserDataByUserIdResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewImportUserDataByUserIdResultFromDict(dict)
}

func NewImportUserDataByUserIdResultFromDict(data map[string]interface{}) ImportUserDataByUserIdResult {
	return ImportUserDataByUserIdResult{
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p ImportUserDataByUserIdResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p ImportUserDataByUserIdResult) Pointer() *ImportUserDataByUserIdResult {
	return &p
}

type CheckImportUserDataByUserIdResult struct {
	Url      *string              `json:"url"`
	Metadata *core.ResultMetadata `json:"metadata"`
}

type CheckImportUserDataByUserIdAsyncResult struct {
	result *CheckImportUserDataByUserIdResult
	err    error
}

func NewCheckImportUserDataByUserIdResultFromJson(data string) CheckImportUserDataByUserIdResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewCheckImportUserDataByUserIdResultFromDict(dict)
}

func NewCheckImportUserDataByUserIdResultFromDict(data map[string]interface{}) CheckImportUserDataByUserIdResult {
	return CheckImportUserDataByUserIdResult{
		Url: func() *string {
			v, ok := data["url"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["url"])
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p CheckImportUserDataByUserIdResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"url": p.Url,
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p CheckImportUserDataByUserIdResult) Pointer() *CheckImportUserDataByUserIdResult {
	return &p
}

type DescribeExperienceModelMastersResult struct {
	Items         []ExperienceModelMaster `json:"items"`
	NextPageToken *string                 `json:"nextPageToken"`
	Metadata      *core.ResultMetadata    `json:"metadata"`
}

type DescribeExperienceModelMastersAsyncResult struct {
	result *DescribeExperienceModelMastersResult
	err    error
}

func NewDescribeExperienceModelMastersResultFromJson(data string) DescribeExperienceModelMastersResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewDescribeExperienceModelMastersResultFromDict(dict)
}

func NewDescribeExperienceModelMastersResultFromDict(data map[string]interface{}) DescribeExperienceModelMastersResult {
	return DescribeExperienceModelMastersResult{
		Items: func() []ExperienceModelMaster {
			if data["items"] == nil {
				return nil
			}
			return CastExperienceModelMasters(core.CastArray(data["items"]))
		}(),
		NextPageToken: func() *string {
			v, ok := data["nextPageToken"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["nextPageToken"])
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p DescribeExperienceModelMastersResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"items": CastExperienceModelMastersFromDict(
			p.Items,
		),
		"nextPageToken": p.NextPageToken,
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p DescribeExperienceModelMastersResult) Pointer() *DescribeExperienceModelMastersResult {
	return &p
}

type CreateExperienceModelMasterResult struct {
	Item     *ExperienceModelMaster `json:"item"`
	Metadata *core.ResultMetadata   `json:"metadata"`
}

type CreateExperienceModelMasterAsyncResult struct {
	result *CreateExperienceModelMasterResult
	err    error
}

func NewCreateExperienceModelMasterResultFromJson(data string) CreateExperienceModelMasterResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewCreateExperienceModelMasterResultFromDict(dict)
}

func NewCreateExperienceModelMasterResultFromDict(data map[string]interface{}) CreateExperienceModelMasterResult {
	return CreateExperienceModelMasterResult{
		Item: func() *ExperienceModelMaster {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewExperienceModelMasterFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p CreateExperienceModelMasterResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p CreateExperienceModelMasterResult) Pointer() *CreateExperienceModelMasterResult {
	return &p
}

type GetExperienceModelMasterResult struct {
	Item     *ExperienceModelMaster `json:"item"`
	Metadata *core.ResultMetadata   `json:"metadata"`
}

type GetExperienceModelMasterAsyncResult struct {
	result *GetExperienceModelMasterResult
	err    error
}

func NewGetExperienceModelMasterResultFromJson(data string) GetExperienceModelMasterResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewGetExperienceModelMasterResultFromDict(dict)
}

func NewGetExperienceModelMasterResultFromDict(data map[string]interface{}) GetExperienceModelMasterResult {
	return GetExperienceModelMasterResult{
		Item: func() *ExperienceModelMaster {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewExperienceModelMasterFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p GetExperienceModelMasterResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p GetExperienceModelMasterResult) Pointer() *GetExperienceModelMasterResult {
	return &p
}

type UpdateExperienceModelMasterResult struct {
	Item     *ExperienceModelMaster `json:"item"`
	Metadata *core.ResultMetadata   `json:"metadata"`
}

type UpdateExperienceModelMasterAsyncResult struct {
	result *UpdateExperienceModelMasterResult
	err    error
}

func NewUpdateExperienceModelMasterResultFromJson(data string) UpdateExperienceModelMasterResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewUpdateExperienceModelMasterResultFromDict(dict)
}

func NewUpdateExperienceModelMasterResultFromDict(data map[string]interface{}) UpdateExperienceModelMasterResult {
	return UpdateExperienceModelMasterResult{
		Item: func() *ExperienceModelMaster {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewExperienceModelMasterFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p UpdateExperienceModelMasterResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p UpdateExperienceModelMasterResult) Pointer() *UpdateExperienceModelMasterResult {
	return &p
}

type DeleteExperienceModelMasterResult struct {
	Item     *ExperienceModelMaster `json:"item"`
	Metadata *core.ResultMetadata   `json:"metadata"`
}

type DeleteExperienceModelMasterAsyncResult struct {
	result *DeleteExperienceModelMasterResult
	err    error
}

func NewDeleteExperienceModelMasterResultFromJson(data string) DeleteExperienceModelMasterResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewDeleteExperienceModelMasterResultFromDict(dict)
}

func NewDeleteExperienceModelMasterResultFromDict(data map[string]interface{}) DeleteExperienceModelMasterResult {
	return DeleteExperienceModelMasterResult{
		Item: func() *ExperienceModelMaster {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewExperienceModelMasterFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p DeleteExperienceModelMasterResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p DeleteExperienceModelMasterResult) Pointer() *DeleteExperienceModelMasterResult {
	return &p
}

type DescribeExperienceModelsResult struct {
	Items    []ExperienceModel    `json:"items"`
	Metadata *core.ResultMetadata `json:"metadata"`
}

type DescribeExperienceModelsAsyncResult struct {
	result *DescribeExperienceModelsResult
	err    error
}

func NewDescribeExperienceModelsResultFromJson(data string) DescribeExperienceModelsResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewDescribeExperienceModelsResultFromDict(dict)
}

func NewDescribeExperienceModelsResultFromDict(data map[string]interface{}) DescribeExperienceModelsResult {
	return DescribeExperienceModelsResult{
		Items: func() []ExperienceModel {
			if data["items"] == nil {
				return nil
			}
			return CastExperienceModels(core.CastArray(data["items"]))
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p DescribeExperienceModelsResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"items": CastExperienceModelsFromDict(
			p.Items,
		),
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p DescribeExperienceModelsResult) Pointer() *DescribeExperienceModelsResult {
	return &p
}

type GetExperienceModelResult struct {
	Item     *ExperienceModel     `json:"item"`
	Metadata *core.ResultMetadata `json:"metadata"`
}

type GetExperienceModelAsyncResult struct {
	result *GetExperienceModelResult
	err    error
}

func NewGetExperienceModelResultFromJson(data string) GetExperienceModelResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewGetExperienceModelResultFromDict(dict)
}

func NewGetExperienceModelResultFromDict(data map[string]interface{}) GetExperienceModelResult {
	return GetExperienceModelResult{
		Item: func() *ExperienceModel {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewExperienceModelFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p GetExperienceModelResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p GetExperienceModelResult) Pointer() *GetExperienceModelResult {
	return &p
}

type DescribeThresholdMastersResult struct {
	Items         []ThresholdMaster    `json:"items"`
	NextPageToken *string              `json:"nextPageToken"`
	Metadata      *core.ResultMetadata `json:"metadata"`
}

type DescribeThresholdMastersAsyncResult struct {
	result *DescribeThresholdMastersResult
	err    error
}

func NewDescribeThresholdMastersResultFromJson(data string) DescribeThresholdMastersResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewDescribeThresholdMastersResultFromDict(dict)
}

func NewDescribeThresholdMastersResultFromDict(data map[string]interface{}) DescribeThresholdMastersResult {
	return DescribeThresholdMastersResult{
		Items: func() []ThresholdMaster {
			if data["items"] == nil {
				return nil
			}
			return CastThresholdMasters(core.CastArray(data["items"]))
		}(),
		NextPageToken: func() *string {
			v, ok := data["nextPageToken"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["nextPageToken"])
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p DescribeThresholdMastersResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"items": CastThresholdMastersFromDict(
			p.Items,
		),
		"nextPageToken": p.NextPageToken,
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p DescribeThresholdMastersResult) Pointer() *DescribeThresholdMastersResult {
	return &p
}

type CreateThresholdMasterResult struct {
	Item     *ThresholdMaster     `json:"item"`
	Metadata *core.ResultMetadata `json:"metadata"`
}

type CreateThresholdMasterAsyncResult struct {
	result *CreateThresholdMasterResult
	err    error
}

func NewCreateThresholdMasterResultFromJson(data string) CreateThresholdMasterResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewCreateThresholdMasterResultFromDict(dict)
}

func NewCreateThresholdMasterResultFromDict(data map[string]interface{}) CreateThresholdMasterResult {
	return CreateThresholdMasterResult{
		Item: func() *ThresholdMaster {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewThresholdMasterFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p CreateThresholdMasterResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p CreateThresholdMasterResult) Pointer() *CreateThresholdMasterResult {
	return &p
}

type GetThresholdMasterResult struct {
	Item     *ThresholdMaster     `json:"item"`
	Metadata *core.ResultMetadata `json:"metadata"`
}

type GetThresholdMasterAsyncResult struct {
	result *GetThresholdMasterResult
	err    error
}

func NewGetThresholdMasterResultFromJson(data string) GetThresholdMasterResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewGetThresholdMasterResultFromDict(dict)
}

func NewGetThresholdMasterResultFromDict(data map[string]interface{}) GetThresholdMasterResult {
	return GetThresholdMasterResult{
		Item: func() *ThresholdMaster {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewThresholdMasterFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p GetThresholdMasterResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p GetThresholdMasterResult) Pointer() *GetThresholdMasterResult {
	return &p
}

type UpdateThresholdMasterResult struct {
	Item     *ThresholdMaster     `json:"item"`
	Metadata *core.ResultMetadata `json:"metadata"`
}

type UpdateThresholdMasterAsyncResult struct {
	result *UpdateThresholdMasterResult
	err    error
}

func NewUpdateThresholdMasterResultFromJson(data string) UpdateThresholdMasterResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewUpdateThresholdMasterResultFromDict(dict)
}

func NewUpdateThresholdMasterResultFromDict(data map[string]interface{}) UpdateThresholdMasterResult {
	return UpdateThresholdMasterResult{
		Item: func() *ThresholdMaster {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewThresholdMasterFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p UpdateThresholdMasterResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p UpdateThresholdMasterResult) Pointer() *UpdateThresholdMasterResult {
	return &p
}

type DeleteThresholdMasterResult struct {
	Item     *ThresholdMaster     `json:"item"`
	Metadata *core.ResultMetadata `json:"metadata"`
}

type DeleteThresholdMasterAsyncResult struct {
	result *DeleteThresholdMasterResult
	err    error
}

func NewDeleteThresholdMasterResultFromJson(data string) DeleteThresholdMasterResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewDeleteThresholdMasterResultFromDict(dict)
}

func NewDeleteThresholdMasterResultFromDict(data map[string]interface{}) DeleteThresholdMasterResult {
	return DeleteThresholdMasterResult{
		Item: func() *ThresholdMaster {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewThresholdMasterFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p DeleteThresholdMasterResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p DeleteThresholdMasterResult) Pointer() *DeleteThresholdMasterResult {
	return &p
}

type ExportMasterResult struct {
	Item     *CurrentExperienceMaster `json:"item"`
	Metadata *core.ResultMetadata     `json:"metadata"`
}

type ExportMasterAsyncResult struct {
	result *ExportMasterResult
	err    error
}

func NewExportMasterResultFromJson(data string) ExportMasterResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewExportMasterResultFromDict(dict)
}

func NewExportMasterResultFromDict(data map[string]interface{}) ExportMasterResult {
	return ExportMasterResult{
		Item: func() *CurrentExperienceMaster {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewCurrentExperienceMasterFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p ExportMasterResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p ExportMasterResult) Pointer() *ExportMasterResult {
	return &p
}

type GetCurrentExperienceMasterResult struct {
	Item     *CurrentExperienceMaster `json:"item"`
	Metadata *core.ResultMetadata     `json:"metadata"`
}

type GetCurrentExperienceMasterAsyncResult struct {
	result *GetCurrentExperienceMasterResult
	err    error
}

func NewGetCurrentExperienceMasterResultFromJson(data string) GetCurrentExperienceMasterResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewGetCurrentExperienceMasterResultFromDict(dict)
}

func NewGetCurrentExperienceMasterResultFromDict(data map[string]interface{}) GetCurrentExperienceMasterResult {
	return GetCurrentExperienceMasterResult{
		Item: func() *CurrentExperienceMaster {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewCurrentExperienceMasterFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p GetCurrentExperienceMasterResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p GetCurrentExperienceMasterResult) Pointer() *GetCurrentExperienceMasterResult {
	return &p
}

type PreUpdateCurrentExperienceMasterResult struct {
	UploadToken *string              `json:"uploadToken"`
	UploadUrl   *string              `json:"uploadUrl"`
	Metadata    *core.ResultMetadata `json:"metadata"`
}

type PreUpdateCurrentExperienceMasterAsyncResult struct {
	result *PreUpdateCurrentExperienceMasterResult
	err    error
}

func NewPreUpdateCurrentExperienceMasterResultFromJson(data string) PreUpdateCurrentExperienceMasterResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewPreUpdateCurrentExperienceMasterResultFromDict(dict)
}

func NewPreUpdateCurrentExperienceMasterResultFromDict(data map[string]interface{}) PreUpdateCurrentExperienceMasterResult {
	return PreUpdateCurrentExperienceMasterResult{
		UploadToken: func() *string {
			v, ok := data["uploadToken"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["uploadToken"])
		}(),
		UploadUrl: func() *string {
			v, ok := data["uploadUrl"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["uploadUrl"])
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p PreUpdateCurrentExperienceMasterResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"uploadToken": p.UploadToken,
		"uploadUrl":   p.UploadUrl,
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p PreUpdateCurrentExperienceMasterResult) Pointer() *PreUpdateCurrentExperienceMasterResult {
	return &p
}

type UpdateCurrentExperienceMasterResult struct {
	Item     *CurrentExperienceMaster `json:"item"`
	Metadata *core.ResultMetadata     `json:"metadata"`
}

type UpdateCurrentExperienceMasterAsyncResult struct {
	result *UpdateCurrentExperienceMasterResult
	err    error
}

func NewUpdateCurrentExperienceMasterResultFromJson(data string) UpdateCurrentExperienceMasterResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewUpdateCurrentExperienceMasterResultFromDict(dict)
}

func NewUpdateCurrentExperienceMasterResultFromDict(data map[string]interface{}) UpdateCurrentExperienceMasterResult {
	return UpdateCurrentExperienceMasterResult{
		Item: func() *CurrentExperienceMaster {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewCurrentExperienceMasterFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p UpdateCurrentExperienceMasterResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p UpdateCurrentExperienceMasterResult) Pointer() *UpdateCurrentExperienceMasterResult {
	return &p
}

type UpdateCurrentExperienceMasterFromGitHubResult struct {
	Item     *CurrentExperienceMaster `json:"item"`
	Metadata *core.ResultMetadata     `json:"metadata"`
}

type UpdateCurrentExperienceMasterFromGitHubAsyncResult struct {
	result *UpdateCurrentExperienceMasterFromGitHubResult
	err    error
}

func NewUpdateCurrentExperienceMasterFromGitHubResultFromJson(data string) UpdateCurrentExperienceMasterFromGitHubResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewUpdateCurrentExperienceMasterFromGitHubResultFromDict(dict)
}

func NewUpdateCurrentExperienceMasterFromGitHubResultFromDict(data map[string]interface{}) UpdateCurrentExperienceMasterFromGitHubResult {
	return UpdateCurrentExperienceMasterFromGitHubResult{
		Item: func() *CurrentExperienceMaster {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewCurrentExperienceMasterFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p UpdateCurrentExperienceMasterFromGitHubResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p UpdateCurrentExperienceMasterFromGitHubResult) Pointer() *UpdateCurrentExperienceMasterFromGitHubResult {
	return &p
}

type DescribeStatusesResult struct {
	Items         []Status             `json:"items"`
	NextPageToken *string              `json:"nextPageToken"`
	Metadata      *core.ResultMetadata `json:"metadata"`
}

type DescribeStatusesAsyncResult struct {
	result *DescribeStatusesResult
	err    error
}

func NewDescribeStatusesResultFromJson(data string) DescribeStatusesResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewDescribeStatusesResultFromDict(dict)
}

func NewDescribeStatusesResultFromDict(data map[string]interface{}) DescribeStatusesResult {
	return DescribeStatusesResult{
		Items: func() []Status {
			if data["items"] == nil {
				return nil
			}
			return CastStatuses(core.CastArray(data["items"]))
		}(),
		NextPageToken: func() *string {
			v, ok := data["nextPageToken"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["nextPageToken"])
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p DescribeStatusesResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"items": CastStatusesFromDict(
			p.Items,
		),
		"nextPageToken": p.NextPageToken,
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p DescribeStatusesResult) Pointer() *DescribeStatusesResult {
	return &p
}

type DescribeStatusesByUserIdResult struct {
	Items         []Status             `json:"items"`
	NextPageToken *string              `json:"nextPageToken"`
	Metadata      *core.ResultMetadata `json:"metadata"`
}

type DescribeStatusesByUserIdAsyncResult struct {
	result *DescribeStatusesByUserIdResult
	err    error
}

func NewDescribeStatusesByUserIdResultFromJson(data string) DescribeStatusesByUserIdResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewDescribeStatusesByUserIdResultFromDict(dict)
}

func NewDescribeStatusesByUserIdResultFromDict(data map[string]interface{}) DescribeStatusesByUserIdResult {
	return DescribeStatusesByUserIdResult{
		Items: func() []Status {
			if data["items"] == nil {
				return nil
			}
			return CastStatuses(core.CastArray(data["items"]))
		}(),
		NextPageToken: func() *string {
			v, ok := data["nextPageToken"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["nextPageToken"])
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p DescribeStatusesByUserIdResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"items": CastStatusesFromDict(
			p.Items,
		),
		"nextPageToken": p.NextPageToken,
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p DescribeStatusesByUserIdResult) Pointer() *DescribeStatusesByUserIdResult {
	return &p
}

type GetStatusResult struct {
	Item     *Status              `json:"item"`
	Metadata *core.ResultMetadata `json:"metadata"`
}

type GetStatusAsyncResult struct {
	result *GetStatusResult
	err    error
}

func NewGetStatusResultFromJson(data string) GetStatusResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewGetStatusResultFromDict(dict)
}

func NewGetStatusResultFromDict(data map[string]interface{}) GetStatusResult {
	return GetStatusResult{
		Item: func() *Status {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewStatusFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p GetStatusResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p GetStatusResult) Pointer() *GetStatusResult {
	return &p
}

type GetStatusByUserIdResult struct {
	Item     *Status              `json:"item"`
	Metadata *core.ResultMetadata `json:"metadata"`
}

type GetStatusByUserIdAsyncResult struct {
	result *GetStatusByUserIdResult
	err    error
}

func NewGetStatusByUserIdResultFromJson(data string) GetStatusByUserIdResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewGetStatusByUserIdResultFromDict(dict)
}

func NewGetStatusByUserIdResultFromDict(data map[string]interface{}) GetStatusByUserIdResult {
	return GetStatusByUserIdResult{
		Item: func() *Status {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewStatusFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p GetStatusByUserIdResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p GetStatusByUserIdResult) Pointer() *GetStatusByUserIdResult {
	return &p
}

type GetStatusWithSignatureResult struct {
	Item      *Status              `json:"item"`
	Body      *string              `json:"body"`
	Signature *string              `json:"signature"`
	Metadata  *core.ResultMetadata `json:"metadata"`
}

type GetStatusWithSignatureAsyncResult struct {
	result *GetStatusWithSignatureResult
	err    error
}

func NewGetStatusWithSignatureResultFromJson(data string) GetStatusWithSignatureResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewGetStatusWithSignatureResultFromDict(dict)
}

func NewGetStatusWithSignatureResultFromDict(data map[string]interface{}) GetStatusWithSignatureResult {
	return GetStatusWithSignatureResult{
		Item: func() *Status {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewStatusFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		Body: func() *string {
			v, ok := data["body"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["body"])
		}(),
		Signature: func() *string {
			v, ok := data["signature"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["signature"])
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p GetStatusWithSignatureResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"body":      p.Body,
		"signature": p.Signature,
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p GetStatusWithSignatureResult) Pointer() *GetStatusWithSignatureResult {
	return &p
}

type GetStatusWithSignatureByUserIdResult struct {
	Item      *Status              `json:"item"`
	Body      *string              `json:"body"`
	Signature *string              `json:"signature"`
	Metadata  *core.ResultMetadata `json:"metadata"`
}

type GetStatusWithSignatureByUserIdAsyncResult struct {
	result *GetStatusWithSignatureByUserIdResult
	err    error
}

func NewGetStatusWithSignatureByUserIdResultFromJson(data string) GetStatusWithSignatureByUserIdResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewGetStatusWithSignatureByUserIdResultFromDict(dict)
}

func NewGetStatusWithSignatureByUserIdResultFromDict(data map[string]interface{}) GetStatusWithSignatureByUserIdResult {
	return GetStatusWithSignatureByUserIdResult{
		Item: func() *Status {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewStatusFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		Body: func() *string {
			v, ok := data["body"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["body"])
		}(),
		Signature: func() *string {
			v, ok := data["signature"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["signature"])
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p GetStatusWithSignatureByUserIdResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"body":      p.Body,
		"signature": p.Signature,
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p GetStatusWithSignatureByUserIdResult) Pointer() *GetStatusWithSignatureByUserIdResult {
	return &p
}

type AddExperienceByUserIdResult struct {
	Item     *Status              `json:"item"`
	Metadata *core.ResultMetadata `json:"metadata"`
}

type AddExperienceByUserIdAsyncResult struct {
	result *AddExperienceByUserIdResult
	err    error
}

func NewAddExperienceByUserIdResultFromJson(data string) AddExperienceByUserIdResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewAddExperienceByUserIdResultFromDict(dict)
}

func NewAddExperienceByUserIdResultFromDict(data map[string]interface{}) AddExperienceByUserIdResult {
	return AddExperienceByUserIdResult{
		Item: func() *Status {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewStatusFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p AddExperienceByUserIdResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p AddExperienceByUserIdResult) Pointer() *AddExperienceByUserIdResult {
	return &p
}

type SubExperienceResult struct {
	Item                 *Status              `json:"item"`
	RevertAcquireActions []AcquireAction      `json:"revertAcquireActions"`
	Metadata             *core.ResultMetadata `json:"metadata"`
}

type SubExperienceAsyncResult struct {
	result *SubExperienceResult
	err    error
}

func NewSubExperienceResultFromJson(data string) SubExperienceResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewSubExperienceResultFromDict(dict)
}

func NewSubExperienceResultFromDict(data map[string]interface{}) SubExperienceResult {
	return SubExperienceResult{
		Item: func() *Status {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewStatusFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		RevertAcquireActions: func() []AcquireAction {
			if data["revertAcquireActions"] == nil {
				return nil
			}
			return CastAcquireActions(core.CastArray(data["revertAcquireActions"]))
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p SubExperienceResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"revertAcquireActions": CastAcquireActionsFromDict(
			p.RevertAcquireActions,
		),
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p SubExperienceResult) Pointer() *SubExperienceResult {
	return &p
}

type SubExperienceByUserIdResult struct {
	Item                 *Status              `json:"item"`
	RevertAcquireActions []AcquireAction      `json:"revertAcquireActions"`
	Metadata             *core.ResultMetadata `json:"metadata"`
}

type SubExperienceByUserIdAsyncResult struct {
	result *SubExperienceByUserIdResult
	err    error
}

func NewSubExperienceByUserIdResultFromJson(data string) SubExperienceByUserIdResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewSubExperienceByUserIdResultFromDict(dict)
}

func NewSubExperienceByUserIdResultFromDict(data map[string]interface{}) SubExperienceByUserIdResult {
	return SubExperienceByUserIdResult{
		Item: func() *Status {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewStatusFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		RevertAcquireActions: func() []AcquireAction {
			if data["revertAcquireActions"] == nil {
				return nil
			}
			return CastAcquireActions(core.CastArray(data["revertAcquireActions"]))
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p SubExperienceByUserIdResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"revertAcquireActions": CastAcquireActionsFromDict(
			p.RevertAcquireActions,
		),
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p SubExperienceByUserIdResult) Pointer() *SubExperienceByUserIdResult {
	return &p
}

type SetExperienceByUserIdResult struct {
	Item     *Status              `json:"item"`
	Old      *Status              `json:"old"`
	Metadata *core.ResultMetadata `json:"metadata"`
}

type SetExperienceByUserIdAsyncResult struct {
	result *SetExperienceByUserIdResult
	err    error
}

func NewSetExperienceByUserIdResultFromJson(data string) SetExperienceByUserIdResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewSetExperienceByUserIdResultFromDict(dict)
}

func NewSetExperienceByUserIdResultFromDict(data map[string]interface{}) SetExperienceByUserIdResult {
	return SetExperienceByUserIdResult{
		Item: func() *Status {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewStatusFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		Old: func() *Status {
			v, ok := data["old"]
			if !ok || v == nil {
				return nil
			}
			return NewStatusFromDict(core.CastMap(data["old"])).Pointer()
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p SetExperienceByUserIdResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"old": func() map[string]interface{} {
			if p.Old == nil {
				return nil
			}
			return p.Old.ToDict()
		}(),
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p SetExperienceByUserIdResult) Pointer() *SetExperienceByUserIdResult {
	return &p
}

type AddRankCapByUserIdResult struct {
	Item     *Status              `json:"item"`
	Metadata *core.ResultMetadata `json:"metadata"`
}

type AddRankCapByUserIdAsyncResult struct {
	result *AddRankCapByUserIdResult
	err    error
}

func NewAddRankCapByUserIdResultFromJson(data string) AddRankCapByUserIdResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewAddRankCapByUserIdResultFromDict(dict)
}

func NewAddRankCapByUserIdResultFromDict(data map[string]interface{}) AddRankCapByUserIdResult {
	return AddRankCapByUserIdResult{
		Item: func() *Status {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewStatusFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p AddRankCapByUserIdResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p AddRankCapByUserIdResult) Pointer() *AddRankCapByUserIdResult {
	return &p
}

type SubRankCapResult struct {
	Item                 *Status              `json:"item"`
	RevertAcquireActions []AcquireAction      `json:"revertAcquireActions"`
	Metadata             *core.ResultMetadata `json:"metadata"`
}

type SubRankCapAsyncResult struct {
	result *SubRankCapResult
	err    error
}

func NewSubRankCapResultFromJson(data string) SubRankCapResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewSubRankCapResultFromDict(dict)
}

func NewSubRankCapResultFromDict(data map[string]interface{}) SubRankCapResult {
	return SubRankCapResult{
		Item: func() *Status {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewStatusFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		RevertAcquireActions: func() []AcquireAction {
			if data["revertAcquireActions"] == nil {
				return nil
			}
			return CastAcquireActions(core.CastArray(data["revertAcquireActions"]))
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p SubRankCapResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"revertAcquireActions": CastAcquireActionsFromDict(
			p.RevertAcquireActions,
		),
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p SubRankCapResult) Pointer() *SubRankCapResult {
	return &p
}

type SubRankCapByUserIdResult struct {
	Item                 *Status              `json:"item"`
	RevertAcquireActions []AcquireAction      `json:"revertAcquireActions"`
	Metadata             *core.ResultMetadata `json:"metadata"`
}

type SubRankCapByUserIdAsyncResult struct {
	result *SubRankCapByUserIdResult
	err    error
}

func NewSubRankCapByUserIdResultFromJson(data string) SubRankCapByUserIdResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewSubRankCapByUserIdResultFromDict(dict)
}

func NewSubRankCapByUserIdResultFromDict(data map[string]interface{}) SubRankCapByUserIdResult {
	return SubRankCapByUserIdResult{
		Item: func() *Status {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewStatusFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		RevertAcquireActions: func() []AcquireAction {
			if data["revertAcquireActions"] == nil {
				return nil
			}
			return CastAcquireActions(core.CastArray(data["revertAcquireActions"]))
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p SubRankCapByUserIdResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"revertAcquireActions": CastAcquireActionsFromDict(
			p.RevertAcquireActions,
		),
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p SubRankCapByUserIdResult) Pointer() *SubRankCapByUserIdResult {
	return &p
}

type SetRankCapByUserIdResult struct {
	Item     *Status              `json:"item"`
	Old      *Status              `json:"old"`
	Metadata *core.ResultMetadata `json:"metadata"`
}

type SetRankCapByUserIdAsyncResult struct {
	result *SetRankCapByUserIdResult
	err    error
}

func NewSetRankCapByUserIdResultFromJson(data string) SetRankCapByUserIdResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewSetRankCapByUserIdResultFromDict(dict)
}

func NewSetRankCapByUserIdResultFromDict(data map[string]interface{}) SetRankCapByUserIdResult {
	return SetRankCapByUserIdResult{
		Item: func() *Status {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewStatusFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		Old: func() *Status {
			v, ok := data["old"]
			if !ok || v == nil {
				return nil
			}
			return NewStatusFromDict(core.CastMap(data["old"])).Pointer()
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p SetRankCapByUserIdResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"old": func() map[string]interface{} {
			if p.Old == nil {
				return nil
			}
			return p.Old.ToDict()
		}(),
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p SetRankCapByUserIdResult) Pointer() *SetRankCapByUserIdResult {
	return &p
}

type DeleteStatusByUserIdResult struct {
	Item     *Status              `json:"item"`
	Metadata *core.ResultMetadata `json:"metadata"`
}

type DeleteStatusByUserIdAsyncResult struct {
	result *DeleteStatusByUserIdResult
	err    error
}

func NewDeleteStatusByUserIdResultFromJson(data string) DeleteStatusByUserIdResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewDeleteStatusByUserIdResultFromDict(dict)
}

func NewDeleteStatusByUserIdResultFromDict(data map[string]interface{}) DeleteStatusByUserIdResult {
	return DeleteStatusByUserIdResult{
		Item: func() *Status {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewStatusFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p DeleteStatusByUserIdResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p DeleteStatusByUserIdResult) Pointer() *DeleteStatusByUserIdResult {
	return &p
}

type VerifyRankResult struct {
	Item     *Status              `json:"item"`
	Metadata *core.ResultMetadata `json:"metadata"`
}

type VerifyRankAsyncResult struct {
	result *VerifyRankResult
	err    error
}

func NewVerifyRankResultFromJson(data string) VerifyRankResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewVerifyRankResultFromDict(dict)
}

func NewVerifyRankResultFromDict(data map[string]interface{}) VerifyRankResult {
	return VerifyRankResult{
		Item: func() *Status {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewStatusFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p VerifyRankResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p VerifyRankResult) Pointer() *VerifyRankResult {
	return &p
}

type VerifyRankByUserIdResult struct {
	Item     *Status              `json:"item"`
	Metadata *core.ResultMetadata `json:"metadata"`
}

type VerifyRankByUserIdAsyncResult struct {
	result *VerifyRankByUserIdResult
	err    error
}

func NewVerifyRankByUserIdResultFromJson(data string) VerifyRankByUserIdResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewVerifyRankByUserIdResultFromDict(dict)
}

func NewVerifyRankByUserIdResultFromDict(data map[string]interface{}) VerifyRankByUserIdResult {
	return VerifyRankByUserIdResult{
		Item: func() *Status {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewStatusFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p VerifyRankByUserIdResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p VerifyRankByUserIdResult) Pointer() *VerifyRankByUserIdResult {
	return &p
}

type VerifyRankCapResult struct {
	Item     *Status              `json:"item"`
	Metadata *core.ResultMetadata `json:"metadata"`
}

type VerifyRankCapAsyncResult struct {
	result *VerifyRankCapResult
	err    error
}

func NewVerifyRankCapResultFromJson(data string) VerifyRankCapResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewVerifyRankCapResultFromDict(dict)
}

func NewVerifyRankCapResultFromDict(data map[string]interface{}) VerifyRankCapResult {
	return VerifyRankCapResult{
		Item: func() *Status {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewStatusFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p VerifyRankCapResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p VerifyRankCapResult) Pointer() *VerifyRankCapResult {
	return &p
}

type VerifyRankCapByUserIdResult struct {
	Item     *Status              `json:"item"`
	Metadata *core.ResultMetadata `json:"metadata"`
}

type VerifyRankCapByUserIdAsyncResult struct {
	result *VerifyRankCapByUserIdResult
	err    error
}

func NewVerifyRankCapByUserIdResultFromJson(data string) VerifyRankCapByUserIdResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewVerifyRankCapByUserIdResultFromDict(dict)
}

func NewVerifyRankCapByUserIdResultFromDict(data map[string]interface{}) VerifyRankCapByUserIdResult {
	return VerifyRankCapByUserIdResult{
		Item: func() *Status {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewStatusFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p VerifyRankCapByUserIdResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p VerifyRankCapByUserIdResult) Pointer() *VerifyRankCapByUserIdResult {
	return &p
}

type AddExperienceByStampSheetResult struct {
	Item     *Status              `json:"item"`
	Metadata *core.ResultMetadata `json:"metadata"`
}

type AddExperienceByStampSheetAsyncResult struct {
	result *AddExperienceByStampSheetResult
	err    error
}

func NewAddExperienceByStampSheetResultFromJson(data string) AddExperienceByStampSheetResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewAddExperienceByStampSheetResultFromDict(dict)
}

func NewAddExperienceByStampSheetResultFromDict(data map[string]interface{}) AddExperienceByStampSheetResult {
	return AddExperienceByStampSheetResult{
		Item: func() *Status {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewStatusFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p AddExperienceByStampSheetResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p AddExperienceByStampSheetResult) Pointer() *AddExperienceByStampSheetResult {
	return &p
}

type SetExperienceByStampSheetResult struct {
	Item     *Status              `json:"item"`
	Metadata *core.ResultMetadata `json:"metadata"`
}

type SetExperienceByStampSheetAsyncResult struct {
	result *SetExperienceByStampSheetResult
	err    error
}

func NewSetExperienceByStampSheetResultFromJson(data string) SetExperienceByStampSheetResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewSetExperienceByStampSheetResultFromDict(dict)
}

func NewSetExperienceByStampSheetResultFromDict(data map[string]interface{}) SetExperienceByStampSheetResult {
	return SetExperienceByStampSheetResult{
		Item: func() *Status {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewStatusFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p SetExperienceByStampSheetResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p SetExperienceByStampSheetResult) Pointer() *SetExperienceByStampSheetResult {
	return &p
}

type SubExperienceByStampTaskResult struct {
	Item            *Status              `json:"item"`
	NewContextStack *string              `json:"newContextStack"`
	Metadata        *core.ResultMetadata `json:"metadata"`
}

type SubExperienceByStampTaskAsyncResult struct {
	result *SubExperienceByStampTaskResult
	err    error
}

func NewSubExperienceByStampTaskResultFromJson(data string) SubExperienceByStampTaskResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewSubExperienceByStampTaskResultFromDict(dict)
}

func NewSubExperienceByStampTaskResultFromDict(data map[string]interface{}) SubExperienceByStampTaskResult {
	return SubExperienceByStampTaskResult{
		Item: func() *Status {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewStatusFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		NewContextStack: func() *string {
			v, ok := data["newContextStack"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["newContextStack"])
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p SubExperienceByStampTaskResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"newContextStack": p.NewContextStack,
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p SubExperienceByStampTaskResult) Pointer() *SubExperienceByStampTaskResult {
	return &p
}

type AddRankCapByStampSheetResult struct {
	Item     *Status              `json:"item"`
	Metadata *core.ResultMetadata `json:"metadata"`
}

type AddRankCapByStampSheetAsyncResult struct {
	result *AddRankCapByStampSheetResult
	err    error
}

func NewAddRankCapByStampSheetResultFromJson(data string) AddRankCapByStampSheetResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewAddRankCapByStampSheetResultFromDict(dict)
}

func NewAddRankCapByStampSheetResultFromDict(data map[string]interface{}) AddRankCapByStampSheetResult {
	return AddRankCapByStampSheetResult{
		Item: func() *Status {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewStatusFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p AddRankCapByStampSheetResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p AddRankCapByStampSheetResult) Pointer() *AddRankCapByStampSheetResult {
	return &p
}

type SubRankCapByStampTaskResult struct {
	Item            *Status              `json:"item"`
	NewContextStack *string              `json:"newContextStack"`
	Metadata        *core.ResultMetadata `json:"metadata"`
}

type SubRankCapByStampTaskAsyncResult struct {
	result *SubRankCapByStampTaskResult
	err    error
}

func NewSubRankCapByStampTaskResultFromJson(data string) SubRankCapByStampTaskResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewSubRankCapByStampTaskResultFromDict(dict)
}

func NewSubRankCapByStampTaskResultFromDict(data map[string]interface{}) SubRankCapByStampTaskResult {
	return SubRankCapByStampTaskResult{
		Item: func() *Status {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewStatusFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		NewContextStack: func() *string {
			v, ok := data["newContextStack"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["newContextStack"])
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p SubRankCapByStampTaskResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"newContextStack": p.NewContextStack,
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p SubRankCapByStampTaskResult) Pointer() *SubRankCapByStampTaskResult {
	return &p
}

type SetRankCapByStampSheetResult struct {
	Item     *Status              `json:"item"`
	Old      *Status              `json:"old"`
	Metadata *core.ResultMetadata `json:"metadata"`
}

type SetRankCapByStampSheetAsyncResult struct {
	result *SetRankCapByStampSheetResult
	err    error
}

func NewSetRankCapByStampSheetResultFromJson(data string) SetRankCapByStampSheetResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewSetRankCapByStampSheetResultFromDict(dict)
}

func NewSetRankCapByStampSheetResultFromDict(data map[string]interface{}) SetRankCapByStampSheetResult {
	return SetRankCapByStampSheetResult{
		Item: func() *Status {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewStatusFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		Old: func() *Status {
			v, ok := data["old"]
			if !ok || v == nil {
				return nil
			}
			return NewStatusFromDict(core.CastMap(data["old"])).Pointer()
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p SetRankCapByStampSheetResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"old": func() map[string]interface{} {
			if p.Old == nil {
				return nil
			}
			return p.Old.ToDict()
		}(),
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p SetRankCapByStampSheetResult) Pointer() *SetRankCapByStampSheetResult {
	return &p
}

type DeleteStatusByStampTaskResult struct {
	Item            *Status              `json:"item"`
	NewContextStack *string              `json:"newContextStack"`
	Metadata        *core.ResultMetadata `json:"metadata"`
}

type DeleteStatusByStampTaskAsyncResult struct {
	result *DeleteStatusByStampTaskResult
	err    error
}

func NewDeleteStatusByStampTaskResultFromJson(data string) DeleteStatusByStampTaskResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewDeleteStatusByStampTaskResultFromDict(dict)
}

func NewDeleteStatusByStampTaskResultFromDict(data map[string]interface{}) DeleteStatusByStampTaskResult {
	return DeleteStatusByStampTaskResult{
		Item: func() *Status {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewStatusFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		NewContextStack: func() *string {
			v, ok := data["newContextStack"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["newContextStack"])
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p DeleteStatusByStampTaskResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"newContextStack": p.NewContextStack,
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p DeleteStatusByStampTaskResult) Pointer() *DeleteStatusByStampTaskResult {
	return &p
}

type MultiplyAcquireActionsByUserIdResult struct {
	Items                     []AcquireAction         `json:"items"`
	TransactionId             *string                 `json:"transactionId"`
	StampSheet                *string                 `json:"stampSheet"`
	StampSheetEncryptionKeyId *string                 `json:"stampSheetEncryptionKeyId"`
	AutoRunStampSheet         *bool                   `json:"autoRunStampSheet"`
	AtomicCommit              *bool                   `json:"atomicCommit"`
	Transaction               *string                 `json:"transaction"`
	TransactionResult         *core.TransactionResult `json:"transactionResult"`
	Metadata                  *core.ResultMetadata    `json:"metadata"`
}

type MultiplyAcquireActionsByUserIdAsyncResult struct {
	result *MultiplyAcquireActionsByUserIdResult
	err    error
}

func NewMultiplyAcquireActionsByUserIdResultFromJson(data string) MultiplyAcquireActionsByUserIdResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewMultiplyAcquireActionsByUserIdResultFromDict(dict)
}

func NewMultiplyAcquireActionsByUserIdResultFromDict(data map[string]interface{}) MultiplyAcquireActionsByUserIdResult {
	return MultiplyAcquireActionsByUserIdResult{
		Items: func() []AcquireAction {
			if data["items"] == nil {
				return nil
			}
			return CastAcquireActions(core.CastArray(data["items"]))
		}(),
		TransactionId: func() *string {
			v, ok := data["transactionId"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["transactionId"])
		}(),
		StampSheet: func() *string {
			v, ok := data["stampSheet"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["stampSheet"])
		}(),
		StampSheetEncryptionKeyId: func() *string {
			v, ok := data["stampSheetEncryptionKeyId"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["stampSheetEncryptionKeyId"])
		}(),
		AutoRunStampSheet: func() *bool {
			v, ok := data["autoRunStampSheet"]
			if !ok || v == nil {
				return nil
			}
			return core.CastBool(data["autoRunStampSheet"])
		}(),
		AtomicCommit: func() *bool {
			v, ok := data["atomicCommit"]
			if !ok || v == nil {
				return nil
			}
			return core.CastBool(data["atomicCommit"])
		}(),
		Transaction: func() *string {
			v, ok := data["transaction"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["transaction"])
		}(),
		TransactionResult: func() *core.TransactionResult {
			v, ok := data["transactionResult"]
			if !ok || v == nil {
				return nil
			}
			return core.NewTransactionResultFromDict(core.CastMap(data["transactionResult"])).Pointer()
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p MultiplyAcquireActionsByUserIdResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"items": CastAcquireActionsFromDict(
			p.Items,
		),
		"transactionId":             p.TransactionId,
		"stampSheet":                p.StampSheet,
		"stampSheetEncryptionKeyId": p.StampSheetEncryptionKeyId,
		"autoRunStampSheet":         p.AutoRunStampSheet,
		"atomicCommit":              p.AtomicCommit,
		"transaction":               p.Transaction,
		"transactionResult": func() map[string]interface{} {
			if p.TransactionResult == nil {
				return nil
			}
			return p.TransactionResult.ToDict()
		}(),
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p MultiplyAcquireActionsByUserIdResult) Pointer() *MultiplyAcquireActionsByUserIdResult {
	return &p
}

type MultiplyAcquireActionsByStampSheetResult struct {
	Items                     []AcquireAction         `json:"items"`
	TransactionId             *string                 `json:"transactionId"`
	StampSheet                *string                 `json:"stampSheet"`
	StampSheetEncryptionKeyId *string                 `json:"stampSheetEncryptionKeyId"`
	AutoRunStampSheet         *bool                   `json:"autoRunStampSheet"`
	AtomicCommit              *bool                   `json:"atomicCommit"`
	Transaction               *string                 `json:"transaction"`
	TransactionResult         *core.TransactionResult `json:"transactionResult"`
	Metadata                  *core.ResultMetadata    `json:"metadata"`
}

type MultiplyAcquireActionsByStampSheetAsyncResult struct {
	result *MultiplyAcquireActionsByStampSheetResult
	err    error
}

func NewMultiplyAcquireActionsByStampSheetResultFromJson(data string) MultiplyAcquireActionsByStampSheetResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewMultiplyAcquireActionsByStampSheetResultFromDict(dict)
}

func NewMultiplyAcquireActionsByStampSheetResultFromDict(data map[string]interface{}) MultiplyAcquireActionsByStampSheetResult {
	return MultiplyAcquireActionsByStampSheetResult{
		Items: func() []AcquireAction {
			if data["items"] == nil {
				return nil
			}
			return CastAcquireActions(core.CastArray(data["items"]))
		}(),
		TransactionId: func() *string {
			v, ok := data["transactionId"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["transactionId"])
		}(),
		StampSheet: func() *string {
			v, ok := data["stampSheet"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["stampSheet"])
		}(),
		StampSheetEncryptionKeyId: func() *string {
			v, ok := data["stampSheetEncryptionKeyId"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["stampSheetEncryptionKeyId"])
		}(),
		AutoRunStampSheet: func() *bool {
			v, ok := data["autoRunStampSheet"]
			if !ok || v == nil {
				return nil
			}
			return core.CastBool(data["autoRunStampSheet"])
		}(),
		AtomicCommit: func() *bool {
			v, ok := data["atomicCommit"]
			if !ok || v == nil {
				return nil
			}
			return core.CastBool(data["atomicCommit"])
		}(),
		Transaction: func() *string {
			v, ok := data["transaction"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["transaction"])
		}(),
		TransactionResult: func() *core.TransactionResult {
			v, ok := data["transactionResult"]
			if !ok || v == nil {
				return nil
			}
			return core.NewTransactionResultFromDict(core.CastMap(data["transactionResult"])).Pointer()
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p MultiplyAcquireActionsByStampSheetResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"items": CastAcquireActionsFromDict(
			p.Items,
		),
		"transactionId":             p.TransactionId,
		"stampSheet":                p.StampSheet,
		"stampSheetEncryptionKeyId": p.StampSheetEncryptionKeyId,
		"autoRunStampSheet":         p.AutoRunStampSheet,
		"atomicCommit":              p.AtomicCommit,
		"transaction":               p.Transaction,
		"transactionResult": func() map[string]interface{} {
			if p.TransactionResult == nil {
				return nil
			}
			return p.TransactionResult.ToDict()
		}(),
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p MultiplyAcquireActionsByStampSheetResult) Pointer() *MultiplyAcquireActionsByStampSheetResult {
	return &p
}

type VerifyRankByStampTaskResult struct {
	Item            *Status              `json:"item"`
	NewContextStack *string              `json:"newContextStack"`
	Metadata        *core.ResultMetadata `json:"metadata"`
}

type VerifyRankByStampTaskAsyncResult struct {
	result *VerifyRankByStampTaskResult
	err    error
}

func NewVerifyRankByStampTaskResultFromJson(data string) VerifyRankByStampTaskResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewVerifyRankByStampTaskResultFromDict(dict)
}

func NewVerifyRankByStampTaskResultFromDict(data map[string]interface{}) VerifyRankByStampTaskResult {
	return VerifyRankByStampTaskResult{
		Item: func() *Status {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewStatusFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		NewContextStack: func() *string {
			v, ok := data["newContextStack"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["newContextStack"])
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p VerifyRankByStampTaskResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"newContextStack": p.NewContextStack,
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p VerifyRankByStampTaskResult) Pointer() *VerifyRankByStampTaskResult {
	return &p
}

type VerifyRankCapByStampTaskResult struct {
	Item            *Status              `json:"item"`
	NewContextStack *string              `json:"newContextStack"`
	Metadata        *core.ResultMetadata `json:"metadata"`
}

type VerifyRankCapByStampTaskAsyncResult struct {
	result *VerifyRankCapByStampTaskResult
	err    error
}

func NewVerifyRankCapByStampTaskResultFromJson(data string) VerifyRankCapByStampTaskResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewVerifyRankCapByStampTaskResultFromDict(dict)
}

func NewVerifyRankCapByStampTaskResultFromDict(data map[string]interface{}) VerifyRankCapByStampTaskResult {
	return VerifyRankCapByStampTaskResult{
		Item: func() *Status {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewStatusFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		NewContextStack: func() *string {
			v, ok := data["newContextStack"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["newContextStack"])
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p VerifyRankCapByStampTaskResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"newContextStack": p.NewContextStack,
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p VerifyRankCapByStampTaskResult) Pointer() *VerifyRankCapByStampTaskResult {
	return &p
}

type GetLevelSyncResult struct {
	Item            *LevelSync           `json:"item"`
	ExperienceModel *ExperienceModel     `json:"experienceModel"`
	Metadata        *core.ResultMetadata `json:"metadata"`
}

type GetLevelSyncAsyncResult struct {
	result *GetLevelSyncResult
	err    error
}

func NewGetLevelSyncResultFromJson(data string) GetLevelSyncResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewGetLevelSyncResultFromDict(dict)
}

func NewGetLevelSyncResultFromDict(data map[string]interface{}) GetLevelSyncResult {
	return GetLevelSyncResult{
		Item: func() *LevelSync {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewLevelSyncFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		ExperienceModel: func() *ExperienceModel {
			v, ok := data["experienceModel"]
			if !ok || v == nil {
				return nil
			}
			return NewExperienceModelFromDict(core.CastMap(data["experienceModel"])).Pointer()
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p GetLevelSyncResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"experienceModel": func() map[string]interface{} {
			if p.ExperienceModel == nil {
				return nil
			}
			return p.ExperienceModel.ToDict()
		}(),
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p GetLevelSyncResult) Pointer() *GetLevelSyncResult {
	return &p
}

type GetLevelSyncByUserIdResult struct {
	Item            *LevelSync           `json:"item"`
	ExperienceModel *ExperienceModel     `json:"experienceModel"`
	Metadata        *core.ResultMetadata `json:"metadata"`
}

type GetLevelSyncByUserIdAsyncResult struct {
	result *GetLevelSyncByUserIdResult
	err    error
}

func NewGetLevelSyncByUserIdResultFromJson(data string) GetLevelSyncByUserIdResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewGetLevelSyncByUserIdResultFromDict(dict)
}

func NewGetLevelSyncByUserIdResultFromDict(data map[string]interface{}) GetLevelSyncByUserIdResult {
	return GetLevelSyncByUserIdResult{
		Item: func() *LevelSync {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewLevelSyncFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		ExperienceModel: func() *ExperienceModel {
			v, ok := data["experienceModel"]
			if !ok || v == nil {
				return nil
			}
			return NewExperienceModelFromDict(core.CastMap(data["experienceModel"])).Pointer()
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p GetLevelSyncByUserIdResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"experienceModel": func() map[string]interface{} {
			if p.ExperienceModel == nil {
				return nil
			}
			return p.ExperienceModel.ToDict()
		}(),
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p GetLevelSyncByUserIdResult) Pointer() *GetLevelSyncByUserIdResult {
	return &p
}

type SetLevelSyncResult struct {
	Item            *LevelSync           `json:"item"`
	ExperienceModel *ExperienceModel     `json:"experienceModel"`
	Metadata        *core.ResultMetadata `json:"metadata"`
}

type SetLevelSyncAsyncResult struct {
	result *SetLevelSyncResult
	err    error
}

func NewSetLevelSyncResultFromJson(data string) SetLevelSyncResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewSetLevelSyncResultFromDict(dict)
}

func NewSetLevelSyncResultFromDict(data map[string]interface{}) SetLevelSyncResult {
	return SetLevelSyncResult{
		Item: func() *LevelSync {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewLevelSyncFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		ExperienceModel: func() *ExperienceModel {
			v, ok := data["experienceModel"]
			if !ok || v == nil {
				return nil
			}
			return NewExperienceModelFromDict(core.CastMap(data["experienceModel"])).Pointer()
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p SetLevelSyncResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"experienceModel": func() map[string]interface{} {
			if p.ExperienceModel == nil {
				return nil
			}
			return p.ExperienceModel.ToDict()
		}(),
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p SetLevelSyncResult) Pointer() *SetLevelSyncResult {
	return &p
}

type SetLevelSyncByUserIdResult struct {
	Item            *LevelSync           `json:"item"`
	ExperienceModel *ExperienceModel     `json:"experienceModel"`
	Metadata        *core.ResultMetadata `json:"metadata"`
}

type SetLevelSyncByUserIdAsyncResult struct {
	result *SetLevelSyncByUserIdResult
	err    error
}

func NewSetLevelSyncByUserIdResultFromJson(data string) SetLevelSyncByUserIdResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewSetLevelSyncByUserIdResultFromDict(dict)
}

func NewSetLevelSyncByUserIdResultFromDict(data map[string]interface{}) SetLevelSyncByUserIdResult {
	return SetLevelSyncByUserIdResult{
		Item: func() *LevelSync {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewLevelSyncFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		ExperienceModel: func() *ExperienceModel {
			v, ok := data["experienceModel"]
			if !ok || v == nil {
				return nil
			}
			return NewExperienceModelFromDict(core.CastMap(data["experienceModel"])).Pointer()
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p SetLevelSyncByUserIdResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"experienceModel": func() map[string]interface{} {
			if p.ExperienceModel == nil {
				return nil
			}
			return p.ExperienceModel.ToDict()
		}(),
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p SetLevelSyncByUserIdResult) Pointer() *SetLevelSyncByUserIdResult {
	return &p
}

type SetLevelSyncCapacityByUserIdResult struct {
	Item            *LevelSync           `json:"item"`
	Old             *LevelSync           `json:"old"`
	ExperienceModel *ExperienceModel     `json:"experienceModel"`
	Metadata        *core.ResultMetadata `json:"metadata"`
}

type SetLevelSyncCapacityByUserIdAsyncResult struct {
	result *SetLevelSyncCapacityByUserIdResult
	err    error
}

func NewSetLevelSyncCapacityByUserIdResultFromJson(data string) SetLevelSyncCapacityByUserIdResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewSetLevelSyncCapacityByUserIdResultFromDict(dict)
}

func NewSetLevelSyncCapacityByUserIdResultFromDict(data map[string]interface{}) SetLevelSyncCapacityByUserIdResult {
	return SetLevelSyncCapacityByUserIdResult{
		Item: func() *LevelSync {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewLevelSyncFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		Old: func() *LevelSync {
			v, ok := data["old"]
			if !ok || v == nil {
				return nil
			}
			return NewLevelSyncFromDict(core.CastMap(data["old"])).Pointer()
		}(),
		ExperienceModel: func() *ExperienceModel {
			v, ok := data["experienceModel"]
			if !ok || v == nil {
				return nil
			}
			return NewExperienceModelFromDict(core.CastMap(data["experienceModel"])).Pointer()
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p SetLevelSyncCapacityByUserIdResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"old": func() map[string]interface{} {
			if p.Old == nil {
				return nil
			}
			return p.Old.ToDict()
		}(),
		"experienceModel": func() map[string]interface{} {
			if p.ExperienceModel == nil {
				return nil
			}
			return p.ExperienceModel.ToDict()
		}(),
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p SetLevelSyncCapacityByUserIdResult) Pointer() *SetLevelSyncCapacityByUserIdResult {
	return &p
}

type AddLevelSyncCapacityByUserIdResult struct {
	Item            *LevelSync           `json:"item"`
	ExperienceModel *ExperienceModel     `json:"experienceModel"`
	Metadata        *core.ResultMetadata `json:"metadata"`
}

type AddLevelSyncCapacityByUserIdAsyncResult struct {
	result *AddLevelSyncCapacityByUserIdResult
	err    error
}

func NewAddLevelSyncCapacityByUserIdResultFromJson(data string) AddLevelSyncCapacityByUserIdResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewAddLevelSyncCapacityByUserIdResultFromDict(dict)
}

func NewAddLevelSyncCapacityByUserIdResultFromDict(data map[string]interface{}) AddLevelSyncCapacityByUserIdResult {
	return AddLevelSyncCapacityByUserIdResult{
		Item: func() *LevelSync {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewLevelSyncFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		ExperienceModel: func() *ExperienceModel {
			v, ok := data["experienceModel"]
			if !ok || v == nil {
				return nil
			}
			return NewExperienceModelFromDict(core.CastMap(data["experienceModel"])).Pointer()
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p AddLevelSyncCapacityByUserIdResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"experienceModel": func() map[string]interface{} {
			if p.ExperienceModel == nil {
				return nil
			}
			return p.ExperienceModel.ToDict()
		}(),
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p AddLevelSyncCapacityByUserIdResult) Pointer() *AddLevelSyncCapacityByUserIdResult {
	return &p
}

type SubLevelSyncCapacityResult struct {
	Item                 *LevelSync           `json:"item"`
	ExperienceModel      *ExperienceModel     `json:"experienceModel"`
	RevertAcquireActions []AcquireAction      `json:"revertAcquireActions"`
	Metadata             *core.ResultMetadata `json:"metadata"`
}

type SubLevelSyncCapacityAsyncResult struct {
	result *SubLevelSyncCapacityResult
	err    error
}

func NewSubLevelSyncCapacityResultFromJson(data string) SubLevelSyncCapacityResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewSubLevelSyncCapacityResultFromDict(dict)
}

func NewSubLevelSyncCapacityResultFromDict(data map[string]interface{}) SubLevelSyncCapacityResult {
	return SubLevelSyncCapacityResult{
		Item: func() *LevelSync {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewLevelSyncFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		ExperienceModel: func() *ExperienceModel {
			v, ok := data["experienceModel"]
			if !ok || v == nil {
				return nil
			}
			return NewExperienceModelFromDict(core.CastMap(data["experienceModel"])).Pointer()
		}(),
		RevertAcquireActions: func() []AcquireAction {
			if data["revertAcquireActions"] == nil {
				return nil
			}
			return CastAcquireActions(core.CastArray(data["revertAcquireActions"]))
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p SubLevelSyncCapacityResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"experienceModel": func() map[string]interface{} {
			if p.ExperienceModel == nil {
				return nil
			}
			return p.ExperienceModel.ToDict()
		}(),
		"revertAcquireActions": CastAcquireActionsFromDict(
			p.RevertAcquireActions,
		),
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p SubLevelSyncCapacityResult) Pointer() *SubLevelSyncCapacityResult {
	return &p
}

type SubLevelSyncCapacityByUserIdResult struct {
	Item                 *LevelSync           `json:"item"`
	ExperienceModel      *ExperienceModel     `json:"experienceModel"`
	RevertAcquireActions []AcquireAction      `json:"revertAcquireActions"`
	Metadata             *core.ResultMetadata `json:"metadata"`
}

type SubLevelSyncCapacityByUserIdAsyncResult struct {
	result *SubLevelSyncCapacityByUserIdResult
	err    error
}

func NewSubLevelSyncCapacityByUserIdResultFromJson(data string) SubLevelSyncCapacityByUserIdResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewSubLevelSyncCapacityByUserIdResultFromDict(dict)
}

func NewSubLevelSyncCapacityByUserIdResultFromDict(data map[string]interface{}) SubLevelSyncCapacityByUserIdResult {
	return SubLevelSyncCapacityByUserIdResult{
		Item: func() *LevelSync {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewLevelSyncFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		ExperienceModel: func() *ExperienceModel {
			v, ok := data["experienceModel"]
			if !ok || v == nil {
				return nil
			}
			return NewExperienceModelFromDict(core.CastMap(data["experienceModel"])).Pointer()
		}(),
		RevertAcquireActions: func() []AcquireAction {
			if data["revertAcquireActions"] == nil {
				return nil
			}
			return CastAcquireActions(core.CastArray(data["revertAcquireActions"]))
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p SubLevelSyncCapacityByUserIdResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"experienceModel": func() map[string]interface{} {
			if p.ExperienceModel == nil {
				return nil
			}
			return p.ExperienceModel.ToDict()
		}(),
		"revertAcquireActions": CastAcquireActionsFromDict(
			p.RevertAcquireActions,
		),
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p SubLevelSyncCapacityByUserIdResult) Pointer() *SubLevelSyncCapacityByUserIdResult {
	return &p
}

type DeleteLevelSyncByUserIdResult struct {
	Item     *LevelSync           `json:"item"`
	Metadata *core.ResultMetadata `json:"metadata"`
}

type DeleteLevelSyncByUserIdAsyncResult struct {
	result *DeleteLevelSyncByUserIdResult
	err    error
}

func NewDeleteLevelSyncByUserIdResultFromJson(data string) DeleteLevelSyncByUserIdResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewDeleteLevelSyncByUserIdResultFromDict(dict)
}

func NewDeleteLevelSyncByUserIdResultFromDict(data map[string]interface{}) DeleteLevelSyncByUserIdResult {
	return DeleteLevelSyncByUserIdResult{
		Item: func() *LevelSync {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewLevelSyncFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p DeleteLevelSyncByUserIdResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p DeleteLevelSyncByUserIdResult) Pointer() *DeleteLevelSyncByUserIdResult {
	return &p
}

type AddLevelSyncCapacityByStampSheetResult struct {
	Item            *LevelSync           `json:"item"`
	ExperienceModel *ExperienceModel     `json:"experienceModel"`
	Metadata        *core.ResultMetadata `json:"metadata"`
}

type AddLevelSyncCapacityByStampSheetAsyncResult struct {
	result *AddLevelSyncCapacityByStampSheetResult
	err    error
}

func NewAddLevelSyncCapacityByStampSheetResultFromJson(data string) AddLevelSyncCapacityByStampSheetResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewAddLevelSyncCapacityByStampSheetResultFromDict(dict)
}

func NewAddLevelSyncCapacityByStampSheetResultFromDict(data map[string]interface{}) AddLevelSyncCapacityByStampSheetResult {
	return AddLevelSyncCapacityByStampSheetResult{
		Item: func() *LevelSync {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewLevelSyncFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		ExperienceModel: func() *ExperienceModel {
			v, ok := data["experienceModel"]
			if !ok || v == nil {
				return nil
			}
			return NewExperienceModelFromDict(core.CastMap(data["experienceModel"])).Pointer()
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p AddLevelSyncCapacityByStampSheetResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"experienceModel": func() map[string]interface{} {
			if p.ExperienceModel == nil {
				return nil
			}
			return p.ExperienceModel.ToDict()
		}(),
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p AddLevelSyncCapacityByStampSheetResult) Pointer() *AddLevelSyncCapacityByStampSheetResult {
	return &p
}

type SubLevelSyncCapacityByStampTaskResult struct {
	Item            *LevelSync           `json:"item"`
	ExperienceModel *ExperienceModel     `json:"experienceModel"`
	NewContextStack *string              `json:"newContextStack"`
	Metadata        *core.ResultMetadata `json:"metadata"`
}

type SubLevelSyncCapacityByStampTaskAsyncResult struct {
	result *SubLevelSyncCapacityByStampTaskResult
	err    error
}

func NewSubLevelSyncCapacityByStampTaskResultFromJson(data string) SubLevelSyncCapacityByStampTaskResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewSubLevelSyncCapacityByStampTaskResultFromDict(dict)
}

func NewSubLevelSyncCapacityByStampTaskResultFromDict(data map[string]interface{}) SubLevelSyncCapacityByStampTaskResult {
	return SubLevelSyncCapacityByStampTaskResult{
		Item: func() *LevelSync {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewLevelSyncFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		ExperienceModel: func() *ExperienceModel {
			v, ok := data["experienceModel"]
			if !ok || v == nil {
				return nil
			}
			return NewExperienceModelFromDict(core.CastMap(data["experienceModel"])).Pointer()
		}(),
		NewContextStack: func() *string {
			v, ok := data["newContextStack"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["newContextStack"])
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p SubLevelSyncCapacityByStampTaskResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"experienceModel": func() map[string]interface{} {
			if p.ExperienceModel == nil {
				return nil
			}
			return p.ExperienceModel.ToDict()
		}(),
		"newContextStack": p.NewContextStack,
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p SubLevelSyncCapacityByStampTaskResult) Pointer() *SubLevelSyncCapacityByStampTaskResult {
	return &p
}

type SetLevelSyncCapacityByStampSheetResult struct {
	Item            *LevelSync           `json:"item"`
	Old             *LevelSync           `json:"old"`
	ExperienceModel *ExperienceModel     `json:"experienceModel"`
	Metadata        *core.ResultMetadata `json:"metadata"`
}

type SetLevelSyncCapacityByStampSheetAsyncResult struct {
	result *SetLevelSyncCapacityByStampSheetResult
	err    error
}

func NewSetLevelSyncCapacityByStampSheetResultFromJson(data string) SetLevelSyncCapacityByStampSheetResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewSetLevelSyncCapacityByStampSheetResultFromDict(dict)
}

func NewSetLevelSyncCapacityByStampSheetResultFromDict(data map[string]interface{}) SetLevelSyncCapacityByStampSheetResult {
	return SetLevelSyncCapacityByStampSheetResult{
		Item: func() *LevelSync {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewLevelSyncFromDict(core.CastMap(data["item"])).Pointer()
		}(),
		Old: func() *LevelSync {
			v, ok := data["old"]
			if !ok || v == nil {
				return nil
			}
			return NewLevelSyncFromDict(core.CastMap(data["old"])).Pointer()
		}(),
		ExperienceModel: func() *ExperienceModel {
			v, ok := data["experienceModel"]
			if !ok || v == nil {
				return nil
			}
			return NewExperienceModelFromDict(core.CastMap(data["experienceModel"])).Pointer()
		}(),
		Metadata: func() *core.ResultMetadata {
			if data["metadata"] == nil {
				return nil
			}
			v := core.NewResultMetadataFromDict(core.CastMap(data["metadata"]))
			return &v
		}(),
	}
}

func (p SetLevelSyncCapacityByStampSheetResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"item": func() map[string]interface{} {
			if p.Item == nil {
				return nil
			}
			return p.Item.ToDict()
		}(),
		"old": func() map[string]interface{} {
			if p.Old == nil {
				return nil
			}
			return p.Old.ToDict()
		}(),
		"experienceModel": func() map[string]interface{} {
			if p.ExperienceModel == nil {
				return nil
			}
			return p.ExperienceModel.ToDict()
		}(),
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p SetLevelSyncCapacityByStampSheetResult) Pointer() *SetLevelSyncCapacityByStampSheetResult {
	return &p
}

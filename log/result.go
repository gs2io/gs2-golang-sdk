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

type QueryAccessLogResult struct {
	Items         []AccessLog          `json:"items"`
	NextPageToken *string              `json:"nextPageToken"`
	TotalCount    *int64               `json:"totalCount"`
	ScanSize      *int64               `json:"scanSize"`
	Metadata      *core.ResultMetadata `json:"metadata"`
}

type QueryAccessLogAsyncResult struct {
	result *QueryAccessLogResult
	err    error
}

func NewQueryAccessLogResultFromJson(data string) QueryAccessLogResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewQueryAccessLogResultFromDict(dict)
}

func NewQueryAccessLogResultFromDict(data map[string]interface{}) QueryAccessLogResult {
	return QueryAccessLogResult{
		Items: func() []AccessLog {
			if data["items"] == nil {
				return nil
			}
			return CastAccessLogs(core.CastArray(data["items"]))
		}(),
		NextPageToken: func() *string {
			v, ok := data["nextPageToken"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["nextPageToken"])
		}(),
		TotalCount: func() *int64 {
			v, ok := data["totalCount"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["totalCount"])
		}(),
		ScanSize: func() *int64 {
			v, ok := data["scanSize"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["scanSize"])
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

func (p QueryAccessLogResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"items": CastAccessLogsFromDict(
			p.Items,
		),
		"nextPageToken": p.NextPageToken,
		"totalCount":    p.TotalCount,
		"scanSize":      p.ScanSize,
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p QueryAccessLogResult) Pointer() *QueryAccessLogResult {
	return &p
}

type CountAccessLogResult struct {
	Items         []AccessLogCount     `json:"items"`
	NextPageToken *string              `json:"nextPageToken"`
	TotalCount    *int64               `json:"totalCount"`
	ScanSize      *int64               `json:"scanSize"`
	Metadata      *core.ResultMetadata `json:"metadata"`
}

type CountAccessLogAsyncResult struct {
	result *CountAccessLogResult
	err    error
}

func NewCountAccessLogResultFromJson(data string) CountAccessLogResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewCountAccessLogResultFromDict(dict)
}

func NewCountAccessLogResultFromDict(data map[string]interface{}) CountAccessLogResult {
	return CountAccessLogResult{
		Items: func() []AccessLogCount {
			if data["items"] == nil {
				return nil
			}
			return CastAccessLogCounts(core.CastArray(data["items"]))
		}(),
		NextPageToken: func() *string {
			v, ok := data["nextPageToken"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["nextPageToken"])
		}(),
		TotalCount: func() *int64 {
			v, ok := data["totalCount"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["totalCount"])
		}(),
		ScanSize: func() *int64 {
			v, ok := data["scanSize"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["scanSize"])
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

func (p CountAccessLogResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"items": CastAccessLogCountsFromDict(
			p.Items,
		),
		"nextPageToken": p.NextPageToken,
		"totalCount":    p.TotalCount,
		"scanSize":      p.ScanSize,
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p CountAccessLogResult) Pointer() *CountAccessLogResult {
	return &p
}

type QueryIssueStampSheetLogResult struct {
	Items         []IssueStampSheetLog `json:"items"`
	NextPageToken *string              `json:"nextPageToken"`
	TotalCount    *int64               `json:"totalCount"`
	ScanSize      *int64               `json:"scanSize"`
	Metadata      *core.ResultMetadata `json:"metadata"`
}

type QueryIssueStampSheetLogAsyncResult struct {
	result *QueryIssueStampSheetLogResult
	err    error
}

func NewQueryIssueStampSheetLogResultFromJson(data string) QueryIssueStampSheetLogResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewQueryIssueStampSheetLogResultFromDict(dict)
}

func NewQueryIssueStampSheetLogResultFromDict(data map[string]interface{}) QueryIssueStampSheetLogResult {
	return QueryIssueStampSheetLogResult{
		Items: func() []IssueStampSheetLog {
			if data["items"] == nil {
				return nil
			}
			return CastIssueStampSheetLogs(core.CastArray(data["items"]))
		}(),
		NextPageToken: func() *string {
			v, ok := data["nextPageToken"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["nextPageToken"])
		}(),
		TotalCount: func() *int64 {
			v, ok := data["totalCount"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["totalCount"])
		}(),
		ScanSize: func() *int64 {
			v, ok := data["scanSize"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["scanSize"])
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

func (p QueryIssueStampSheetLogResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"items": CastIssueStampSheetLogsFromDict(
			p.Items,
		),
		"nextPageToken": p.NextPageToken,
		"totalCount":    p.TotalCount,
		"scanSize":      p.ScanSize,
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p QueryIssueStampSheetLogResult) Pointer() *QueryIssueStampSheetLogResult {
	return &p
}

type CountIssueStampSheetLogResult struct {
	Items         []IssueStampSheetLogCount `json:"items"`
	NextPageToken *string                   `json:"nextPageToken"`
	TotalCount    *int64                    `json:"totalCount"`
	ScanSize      *int64                    `json:"scanSize"`
	Metadata      *core.ResultMetadata      `json:"metadata"`
}

type CountIssueStampSheetLogAsyncResult struct {
	result *CountIssueStampSheetLogResult
	err    error
}

func NewCountIssueStampSheetLogResultFromJson(data string) CountIssueStampSheetLogResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewCountIssueStampSheetLogResultFromDict(dict)
}

func NewCountIssueStampSheetLogResultFromDict(data map[string]interface{}) CountIssueStampSheetLogResult {
	return CountIssueStampSheetLogResult{
		Items: func() []IssueStampSheetLogCount {
			if data["items"] == nil {
				return nil
			}
			return CastIssueStampSheetLogCounts(core.CastArray(data["items"]))
		}(),
		NextPageToken: func() *string {
			v, ok := data["nextPageToken"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["nextPageToken"])
		}(),
		TotalCount: func() *int64 {
			v, ok := data["totalCount"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["totalCount"])
		}(),
		ScanSize: func() *int64 {
			v, ok := data["scanSize"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["scanSize"])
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

func (p CountIssueStampSheetLogResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"items": CastIssueStampSheetLogCountsFromDict(
			p.Items,
		),
		"nextPageToken": p.NextPageToken,
		"totalCount":    p.TotalCount,
		"scanSize":      p.ScanSize,
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p CountIssueStampSheetLogResult) Pointer() *CountIssueStampSheetLogResult {
	return &p
}

type QueryExecuteStampSheetLogResult struct {
	Items         []ExecuteStampSheetLog `json:"items"`
	NextPageToken *string                `json:"nextPageToken"`
	TotalCount    *int64                 `json:"totalCount"`
	ScanSize      *int64                 `json:"scanSize"`
	Metadata      *core.ResultMetadata   `json:"metadata"`
}

type QueryExecuteStampSheetLogAsyncResult struct {
	result *QueryExecuteStampSheetLogResult
	err    error
}

func NewQueryExecuteStampSheetLogResultFromJson(data string) QueryExecuteStampSheetLogResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewQueryExecuteStampSheetLogResultFromDict(dict)
}

func NewQueryExecuteStampSheetLogResultFromDict(data map[string]interface{}) QueryExecuteStampSheetLogResult {
	return QueryExecuteStampSheetLogResult{
		Items: func() []ExecuteStampSheetLog {
			if data["items"] == nil {
				return nil
			}
			return CastExecuteStampSheetLogs(core.CastArray(data["items"]))
		}(),
		NextPageToken: func() *string {
			v, ok := data["nextPageToken"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["nextPageToken"])
		}(),
		TotalCount: func() *int64 {
			v, ok := data["totalCount"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["totalCount"])
		}(),
		ScanSize: func() *int64 {
			v, ok := data["scanSize"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["scanSize"])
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

func (p QueryExecuteStampSheetLogResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"items": CastExecuteStampSheetLogsFromDict(
			p.Items,
		),
		"nextPageToken": p.NextPageToken,
		"totalCount":    p.TotalCount,
		"scanSize":      p.ScanSize,
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p QueryExecuteStampSheetLogResult) Pointer() *QueryExecuteStampSheetLogResult {
	return &p
}

type CountExecuteStampSheetLogResult struct {
	Items         []ExecuteStampSheetLogCount `json:"items"`
	NextPageToken *string                     `json:"nextPageToken"`
	TotalCount    *int64                      `json:"totalCount"`
	ScanSize      *int64                      `json:"scanSize"`
	Metadata      *core.ResultMetadata        `json:"metadata"`
}

type CountExecuteStampSheetLogAsyncResult struct {
	result *CountExecuteStampSheetLogResult
	err    error
}

func NewCountExecuteStampSheetLogResultFromJson(data string) CountExecuteStampSheetLogResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewCountExecuteStampSheetLogResultFromDict(dict)
}

func NewCountExecuteStampSheetLogResultFromDict(data map[string]interface{}) CountExecuteStampSheetLogResult {
	return CountExecuteStampSheetLogResult{
		Items: func() []ExecuteStampSheetLogCount {
			if data["items"] == nil {
				return nil
			}
			return CastExecuteStampSheetLogCounts(core.CastArray(data["items"]))
		}(),
		NextPageToken: func() *string {
			v, ok := data["nextPageToken"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["nextPageToken"])
		}(),
		TotalCount: func() *int64 {
			v, ok := data["totalCount"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["totalCount"])
		}(),
		ScanSize: func() *int64 {
			v, ok := data["scanSize"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["scanSize"])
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

func (p CountExecuteStampSheetLogResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"items": CastExecuteStampSheetLogCountsFromDict(
			p.Items,
		),
		"nextPageToken": p.NextPageToken,
		"totalCount":    p.TotalCount,
		"scanSize":      p.ScanSize,
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p CountExecuteStampSheetLogResult) Pointer() *CountExecuteStampSheetLogResult {
	return &p
}

type QueryExecuteStampTaskLogResult struct {
	Items         []ExecuteStampTaskLog `json:"items"`
	NextPageToken *string               `json:"nextPageToken"`
	TotalCount    *int64                `json:"totalCount"`
	ScanSize      *int64                `json:"scanSize"`
	Metadata      *core.ResultMetadata  `json:"metadata"`
}

type QueryExecuteStampTaskLogAsyncResult struct {
	result *QueryExecuteStampTaskLogResult
	err    error
}

func NewQueryExecuteStampTaskLogResultFromJson(data string) QueryExecuteStampTaskLogResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewQueryExecuteStampTaskLogResultFromDict(dict)
}

func NewQueryExecuteStampTaskLogResultFromDict(data map[string]interface{}) QueryExecuteStampTaskLogResult {
	return QueryExecuteStampTaskLogResult{
		Items: func() []ExecuteStampTaskLog {
			if data["items"] == nil {
				return nil
			}
			return CastExecuteStampTaskLogs(core.CastArray(data["items"]))
		}(),
		NextPageToken: func() *string {
			v, ok := data["nextPageToken"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["nextPageToken"])
		}(),
		TotalCount: func() *int64 {
			v, ok := data["totalCount"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["totalCount"])
		}(),
		ScanSize: func() *int64 {
			v, ok := data["scanSize"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["scanSize"])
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

func (p QueryExecuteStampTaskLogResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"items": CastExecuteStampTaskLogsFromDict(
			p.Items,
		),
		"nextPageToken": p.NextPageToken,
		"totalCount":    p.TotalCount,
		"scanSize":      p.ScanSize,
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p QueryExecuteStampTaskLogResult) Pointer() *QueryExecuteStampTaskLogResult {
	return &p
}

type CountExecuteStampTaskLogResult struct {
	Items         []ExecuteStampTaskLogCount `json:"items"`
	NextPageToken *string                    `json:"nextPageToken"`
	TotalCount    *int64                     `json:"totalCount"`
	ScanSize      *int64                     `json:"scanSize"`
	Metadata      *core.ResultMetadata       `json:"metadata"`
}

type CountExecuteStampTaskLogAsyncResult struct {
	result *CountExecuteStampTaskLogResult
	err    error
}

func NewCountExecuteStampTaskLogResultFromJson(data string) CountExecuteStampTaskLogResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewCountExecuteStampTaskLogResultFromDict(dict)
}

func NewCountExecuteStampTaskLogResultFromDict(data map[string]interface{}) CountExecuteStampTaskLogResult {
	return CountExecuteStampTaskLogResult{
		Items: func() []ExecuteStampTaskLogCount {
			if data["items"] == nil {
				return nil
			}
			return CastExecuteStampTaskLogCounts(core.CastArray(data["items"]))
		}(),
		NextPageToken: func() *string {
			v, ok := data["nextPageToken"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["nextPageToken"])
		}(),
		TotalCount: func() *int64 {
			v, ok := data["totalCount"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["totalCount"])
		}(),
		ScanSize: func() *int64 {
			v, ok := data["scanSize"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["scanSize"])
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

func (p CountExecuteStampTaskLogResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"items": CastExecuteStampTaskLogCountsFromDict(
			p.Items,
		),
		"nextPageToken": p.NextPageToken,
		"totalCount":    p.TotalCount,
		"scanSize":      p.ScanSize,
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p CountExecuteStampTaskLogResult) Pointer() *CountExecuteStampTaskLogResult {
	return &p
}

type QueryInGameLogResult struct {
	Items         []InGameLog          `json:"items"`
	NextPageToken *string              `json:"nextPageToken"`
	TotalCount    *int64               `json:"totalCount"`
	ScanSize      *int64               `json:"scanSize"`
	Metadata      *core.ResultMetadata `json:"metadata"`
}

type QueryInGameLogAsyncResult struct {
	result *QueryInGameLogResult
	err    error
}

func NewQueryInGameLogResultFromJson(data string) QueryInGameLogResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewQueryInGameLogResultFromDict(dict)
}

func NewQueryInGameLogResultFromDict(data map[string]interface{}) QueryInGameLogResult {
	return QueryInGameLogResult{
		Items: func() []InGameLog {
			if data["items"] == nil {
				return nil
			}
			return CastInGameLogs(core.CastArray(data["items"]))
		}(),
		NextPageToken: func() *string {
			v, ok := data["nextPageToken"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["nextPageToken"])
		}(),
		TotalCount: func() *int64 {
			v, ok := data["totalCount"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["totalCount"])
		}(),
		ScanSize: func() *int64 {
			v, ok := data["scanSize"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["scanSize"])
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

func (p QueryInGameLogResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"items": CastInGameLogsFromDict(
			p.Items,
		),
		"nextPageToken": p.NextPageToken,
		"totalCount":    p.TotalCount,
		"scanSize":      p.ScanSize,
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p QueryInGameLogResult) Pointer() *QueryInGameLogResult {
	return &p
}

type SendInGameLogResult struct {
	Item     *InGameLog           `json:"item"`
	Metadata *core.ResultMetadata `json:"metadata"`
}

type SendInGameLogAsyncResult struct {
	result *SendInGameLogResult
	err    error
}

func NewSendInGameLogResultFromJson(data string) SendInGameLogResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewSendInGameLogResultFromDict(dict)
}

func NewSendInGameLogResultFromDict(data map[string]interface{}) SendInGameLogResult {
	return SendInGameLogResult{
		Item: func() *InGameLog {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewInGameLogFromDict(core.CastMap(data["item"])).Pointer()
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

func (p SendInGameLogResult) ToDict() map[string]interface{} {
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

func (p SendInGameLogResult) Pointer() *SendInGameLogResult {
	return &p
}

type SendInGameLogByUserIdResult struct {
	Item     *InGameLog           `json:"item"`
	Metadata *core.ResultMetadata `json:"metadata"`
}

type SendInGameLogByUserIdAsyncResult struct {
	result *SendInGameLogByUserIdResult
	err    error
}

func NewSendInGameLogByUserIdResultFromJson(data string) SendInGameLogByUserIdResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewSendInGameLogByUserIdResultFromDict(dict)
}

func NewSendInGameLogByUserIdResultFromDict(data map[string]interface{}) SendInGameLogByUserIdResult {
	return SendInGameLogByUserIdResult{
		Item: func() *InGameLog {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewInGameLogFromDict(core.CastMap(data["item"])).Pointer()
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

func (p SendInGameLogByUserIdResult) ToDict() map[string]interface{} {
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

func (p SendInGameLogByUserIdResult) Pointer() *SendInGameLogByUserIdResult {
	return &p
}

type QueryAccessLogWithTelemetryResult struct {
	Items         []AccessLogWithTelemetry `json:"items"`
	NextPageToken *string                  `json:"nextPageToken"`
	TotalCount    *int64                   `json:"totalCount"`
	ScanSize      *int64                   `json:"scanSize"`
	Metadata      *core.ResultMetadata     `json:"metadata"`
}

type QueryAccessLogWithTelemetryAsyncResult struct {
	result *QueryAccessLogWithTelemetryResult
	err    error
}

func NewQueryAccessLogWithTelemetryResultFromJson(data string) QueryAccessLogWithTelemetryResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewQueryAccessLogWithTelemetryResultFromDict(dict)
}

func NewQueryAccessLogWithTelemetryResultFromDict(data map[string]interface{}) QueryAccessLogWithTelemetryResult {
	return QueryAccessLogWithTelemetryResult{
		Items: func() []AccessLogWithTelemetry {
			if data["items"] == nil {
				return nil
			}
			return CastAccessLogWithTelemetries(core.CastArray(data["items"]))
		}(),
		NextPageToken: func() *string {
			v, ok := data["nextPageToken"]
			if !ok || v == nil {
				return nil
			}
			return core.CastString(data["nextPageToken"])
		}(),
		TotalCount: func() *int64 {
			v, ok := data["totalCount"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["totalCount"])
		}(),
		ScanSize: func() *int64 {
			v, ok := data["scanSize"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["scanSize"])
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

func (p QueryAccessLogWithTelemetryResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"items": CastAccessLogWithTelemetriesFromDict(
			p.Items,
		),
		"nextPageToken": p.NextPageToken,
		"totalCount":    p.TotalCount,
		"scanSize":      p.ScanSize,
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p QueryAccessLogWithTelemetryResult) Pointer() *QueryAccessLogWithTelemetryResult {
	return &p
}

type DescribeInsightsResult struct {
	Items         []Insight            `json:"items"`
	NextPageToken *string              `json:"nextPageToken"`
	Metadata      *core.ResultMetadata `json:"metadata"`
}

type DescribeInsightsAsyncResult struct {
	result *DescribeInsightsResult
	err    error
}

func NewDescribeInsightsResultFromJson(data string) DescribeInsightsResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewDescribeInsightsResultFromDict(dict)
}

func NewDescribeInsightsResultFromDict(data map[string]interface{}) DescribeInsightsResult {
	return DescribeInsightsResult{
		Items: func() []Insight {
			if data["items"] == nil {
				return nil
			}
			return CastInsights(core.CastArray(data["items"]))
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

func (p DescribeInsightsResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"items": CastInsightsFromDict(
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

func (p DescribeInsightsResult) Pointer() *DescribeInsightsResult {
	return &p
}

type CreateInsightResult struct {
	Item     *Insight             `json:"item"`
	Metadata *core.ResultMetadata `json:"metadata"`
}

type CreateInsightAsyncResult struct {
	result *CreateInsightResult
	err    error
}

func NewCreateInsightResultFromJson(data string) CreateInsightResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewCreateInsightResultFromDict(dict)
}

func NewCreateInsightResultFromDict(data map[string]interface{}) CreateInsightResult {
	return CreateInsightResult{
		Item: func() *Insight {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewInsightFromDict(core.CastMap(data["item"])).Pointer()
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

func (p CreateInsightResult) ToDict() map[string]interface{} {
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

func (p CreateInsightResult) Pointer() *CreateInsightResult {
	return &p
}

type GetInsightResult struct {
	Item     *Insight             `json:"item"`
	Metadata *core.ResultMetadata `json:"metadata"`
}

type GetInsightAsyncResult struct {
	result *GetInsightResult
	err    error
}

func NewGetInsightResultFromJson(data string) GetInsightResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewGetInsightResultFromDict(dict)
}

func NewGetInsightResultFromDict(data map[string]interface{}) GetInsightResult {
	return GetInsightResult{
		Item: func() *Insight {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewInsightFromDict(core.CastMap(data["item"])).Pointer()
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

func (p GetInsightResult) ToDict() map[string]interface{} {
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

func (p GetInsightResult) Pointer() *GetInsightResult {
	return &p
}

type DeleteInsightResult struct {
	Item     *Insight             `json:"item"`
	Metadata *core.ResultMetadata `json:"metadata"`
}

type DeleteInsightAsyncResult struct {
	result *DeleteInsightResult
	err    error
}

func NewDeleteInsightResultFromJson(data string) DeleteInsightResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewDeleteInsightResultFromDict(dict)
}

func NewDeleteInsightResultFromDict(data map[string]interface{}) DeleteInsightResult {
	return DeleteInsightResult{
		Item: func() *Insight {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewInsightFromDict(core.CastMap(data["item"])).Pointer()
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

func (p DeleteInsightResult) ToDict() map[string]interface{} {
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

func (p DeleteInsightResult) Pointer() *DeleteInsightResult {
	return &p
}

type DescribeFacetModelsResult struct {
	Items         []FacetModel         `json:"items"`
	NextPageToken *string              `json:"nextPageToken"`
	Metadata      *core.ResultMetadata `json:"metadata"`
}

type DescribeFacetModelsAsyncResult struct {
	result *DescribeFacetModelsResult
	err    error
}

func NewDescribeFacetModelsResultFromJson(data string) DescribeFacetModelsResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewDescribeFacetModelsResultFromDict(dict)
}

func NewDescribeFacetModelsResultFromDict(data map[string]interface{}) DescribeFacetModelsResult {
	return DescribeFacetModelsResult{
		Items: func() []FacetModel {
			if data["items"] == nil {
				return nil
			}
			return CastFacetModels(core.CastArray(data["items"]))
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

func (p DescribeFacetModelsResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"items": CastFacetModelsFromDict(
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

func (p DescribeFacetModelsResult) Pointer() *DescribeFacetModelsResult {
	return &p
}

type CreateFacetModelResult struct {
	Item     *FacetModel          `json:"item"`
	Metadata *core.ResultMetadata `json:"metadata"`
}

type CreateFacetModelAsyncResult struct {
	result *CreateFacetModelResult
	err    error
}

func NewCreateFacetModelResultFromJson(data string) CreateFacetModelResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewCreateFacetModelResultFromDict(dict)
}

func NewCreateFacetModelResultFromDict(data map[string]interface{}) CreateFacetModelResult {
	return CreateFacetModelResult{
		Item: func() *FacetModel {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewFacetModelFromDict(core.CastMap(data["item"])).Pointer()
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

func (p CreateFacetModelResult) ToDict() map[string]interface{} {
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

func (p CreateFacetModelResult) Pointer() *CreateFacetModelResult {
	return &p
}

type GetFacetModelResult struct {
	Item     *FacetModel          `json:"item"`
	Metadata *core.ResultMetadata `json:"metadata"`
}

type GetFacetModelAsyncResult struct {
	result *GetFacetModelResult
	err    error
}

func NewGetFacetModelResultFromJson(data string) GetFacetModelResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewGetFacetModelResultFromDict(dict)
}

func NewGetFacetModelResultFromDict(data map[string]interface{}) GetFacetModelResult {
	return GetFacetModelResult{
		Item: func() *FacetModel {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewFacetModelFromDict(core.CastMap(data["item"])).Pointer()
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

func (p GetFacetModelResult) ToDict() map[string]interface{} {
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

func (p GetFacetModelResult) Pointer() *GetFacetModelResult {
	return &p
}

type UpdateFacetModelResult struct {
	Item     *FacetModel          `json:"item"`
	Metadata *core.ResultMetadata `json:"metadata"`
}

type UpdateFacetModelAsyncResult struct {
	result *UpdateFacetModelResult
	err    error
}

func NewUpdateFacetModelResultFromJson(data string) UpdateFacetModelResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewUpdateFacetModelResultFromDict(dict)
}

func NewUpdateFacetModelResultFromDict(data map[string]interface{}) UpdateFacetModelResult {
	return UpdateFacetModelResult{
		Item: func() *FacetModel {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewFacetModelFromDict(core.CastMap(data["item"])).Pointer()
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

func (p UpdateFacetModelResult) ToDict() map[string]interface{} {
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

func (p UpdateFacetModelResult) Pointer() *UpdateFacetModelResult {
	return &p
}

type DeleteFacetModelResult struct {
	Item     *FacetModel          `json:"item"`
	Metadata *core.ResultMetadata `json:"metadata"`
}

type DeleteFacetModelAsyncResult struct {
	result *DeleteFacetModelResult
	err    error
}

func NewDeleteFacetModelResultFromJson(data string) DeleteFacetModelResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewDeleteFacetModelResultFromDict(dict)
}

func NewDeleteFacetModelResultFromDict(data map[string]interface{}) DeleteFacetModelResult {
	return DeleteFacetModelResult{
		Item: func() *FacetModel {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewFacetModelFromDict(core.CastMap(data["item"])).Pointer()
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

func (p DeleteFacetModelResult) ToDict() map[string]interface{} {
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

func (p DeleteFacetModelResult) Pointer() *DeleteFacetModelResult {
	return &p
}

type DescribeDashboardsResult struct {
	Items         []Dashboard          `json:"items"`
	NextPageToken *string              `json:"nextPageToken"`
	Metadata      *core.ResultMetadata `json:"metadata"`
}

type DescribeDashboardsAsyncResult struct {
	result *DescribeDashboardsResult
	err    error
}

func NewDescribeDashboardsResultFromJson(data string) DescribeDashboardsResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewDescribeDashboardsResultFromDict(dict)
}

func NewDescribeDashboardsResultFromDict(data map[string]interface{}) DescribeDashboardsResult {
	return DescribeDashboardsResult{
		Items: func() []Dashboard {
			if data["items"] == nil {
				return nil
			}
			return CastDashboards(core.CastArray(data["items"]))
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

func (p DescribeDashboardsResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"items": CastDashboardsFromDict(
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

func (p DescribeDashboardsResult) Pointer() *DescribeDashboardsResult {
	return &p
}

type CreateDashboardResult struct {
	Item     *Dashboard           `json:"item"`
	Metadata *core.ResultMetadata `json:"metadata"`
}

type CreateDashboardAsyncResult struct {
	result *CreateDashboardResult
	err    error
}

func NewCreateDashboardResultFromJson(data string) CreateDashboardResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewCreateDashboardResultFromDict(dict)
}

func NewCreateDashboardResultFromDict(data map[string]interface{}) CreateDashboardResult {
	return CreateDashboardResult{
		Item: func() *Dashboard {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewDashboardFromDict(core.CastMap(data["item"])).Pointer()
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

func (p CreateDashboardResult) ToDict() map[string]interface{} {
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

func (p CreateDashboardResult) Pointer() *CreateDashboardResult {
	return &p
}

type GetDashboardResult struct {
	Item     *Dashboard           `json:"item"`
	Metadata *core.ResultMetadata `json:"metadata"`
}

type GetDashboardAsyncResult struct {
	result *GetDashboardResult
	err    error
}

func NewGetDashboardResultFromJson(data string) GetDashboardResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewGetDashboardResultFromDict(dict)
}

func NewGetDashboardResultFromDict(data map[string]interface{}) GetDashboardResult {
	return GetDashboardResult{
		Item: func() *Dashboard {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewDashboardFromDict(core.CastMap(data["item"])).Pointer()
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

func (p GetDashboardResult) ToDict() map[string]interface{} {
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

func (p GetDashboardResult) Pointer() *GetDashboardResult {
	return &p
}

type UpdateDashboardResult struct {
	Item     *Dashboard           `json:"item"`
	Metadata *core.ResultMetadata `json:"metadata"`
}

type UpdateDashboardAsyncResult struct {
	result *UpdateDashboardResult
	err    error
}

func NewUpdateDashboardResultFromJson(data string) UpdateDashboardResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewUpdateDashboardResultFromDict(dict)
}

func NewUpdateDashboardResultFromDict(data map[string]interface{}) UpdateDashboardResult {
	return UpdateDashboardResult{
		Item: func() *Dashboard {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewDashboardFromDict(core.CastMap(data["item"])).Pointer()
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

func (p UpdateDashboardResult) ToDict() map[string]interface{} {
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

func (p UpdateDashboardResult) Pointer() *UpdateDashboardResult {
	return &p
}

type DuplicateDashboardResult struct {
	Item     *Dashboard           `json:"item"`
	Metadata *core.ResultMetadata `json:"metadata"`
}

type DuplicateDashboardAsyncResult struct {
	result *DuplicateDashboardResult
	err    error
}

func NewDuplicateDashboardResultFromJson(data string) DuplicateDashboardResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewDuplicateDashboardResultFromDict(dict)
}

func NewDuplicateDashboardResultFromDict(data map[string]interface{}) DuplicateDashboardResult {
	return DuplicateDashboardResult{
		Item: func() *Dashboard {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewDashboardFromDict(core.CastMap(data["item"])).Pointer()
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

func (p DuplicateDashboardResult) ToDict() map[string]interface{} {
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

func (p DuplicateDashboardResult) Pointer() *DuplicateDashboardResult {
	return &p
}

type DeleteDashboardResult struct {
	Item     *Dashboard           `json:"item"`
	Metadata *core.ResultMetadata `json:"metadata"`
}

type DeleteDashboardAsyncResult struct {
	result *DeleteDashboardResult
	err    error
}

func NewDeleteDashboardResultFromJson(data string) DeleteDashboardResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewDeleteDashboardResultFromDict(dict)
}

func NewDeleteDashboardResultFromDict(data map[string]interface{}) DeleteDashboardResult {
	return DeleteDashboardResult{
		Item: func() *Dashboard {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewDashboardFromDict(core.CastMap(data["item"])).Pointer()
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

func (p DeleteDashboardResult) ToDict() map[string]interface{} {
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

func (p DeleteDashboardResult) Pointer() *DeleteDashboardResult {
	return &p
}

type QueryLogResult struct {
	Items           []LogEntry           `json:"items"`
	TotalEntryCount *int32               `json:"totalEntryCount"`
	NextPageToken   *string              `json:"nextPageToken"`
	Metadata        *core.ResultMetadata `json:"metadata"`
}

type QueryLogAsyncResult struct {
	result *QueryLogResult
	err    error
}

func NewQueryLogResultFromJson(data string) QueryLogResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewQueryLogResultFromDict(dict)
}

func NewQueryLogResultFromDict(data map[string]interface{}) QueryLogResult {
	return QueryLogResult{
		Items: func() []LogEntry {
			if data["items"] == nil {
				return nil
			}
			return CastLogEntries(core.CastArray(data["items"]))
		}(),
		TotalEntryCount: func() *int32 {
			v, ok := data["totalEntryCount"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt32(data["totalEntryCount"])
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

func (p QueryLogResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"items": CastLogEntriesFromDict(
			p.Items,
		),
		"totalEntryCount": p.TotalEntryCount,
		"nextPageToken":   p.NextPageToken,
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p QueryLogResult) Pointer() *QueryLogResult {
	return &p
}

type GetLogResult struct {
	Item     *LogEntry            `json:"item"`
	Metadata *core.ResultMetadata `json:"metadata"`
}

type GetLogAsyncResult struct {
	result *GetLogResult
	err    error
}

func NewGetLogResultFromJson(data string) GetLogResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewGetLogResultFromDict(dict)
}

func NewGetLogResultFromDict(data map[string]interface{}) GetLogResult {
	return GetLogResult{
		Item: func() *LogEntry {
			v, ok := data["item"]
			if !ok || v == nil {
				return nil
			}
			return NewLogEntryFromDict(core.CastMap(data["item"])).Pointer()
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

func (p GetLogResult) ToDict() map[string]interface{} {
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

func (p GetLogResult) Pointer() *GetLogResult {
	return &p
}

type QueryFacetsResult struct {
	Items    []Facet              `json:"items"`
	Metadata *core.ResultMetadata `json:"metadata"`
}

type QueryFacetsAsyncResult struct {
	result *QueryFacetsResult
	err    error
}

func NewQueryFacetsResultFromJson(data string) QueryFacetsResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewQueryFacetsResultFromDict(dict)
}

func NewQueryFacetsResultFromDict(data map[string]interface{}) QueryFacetsResult {
	return QueryFacetsResult{
		Items: func() []Facet {
			if data["items"] == nil {
				return nil
			}
			return CastFacets(core.CastArray(data["items"]))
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

func (p QueryFacetsResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"items": CastFacetsFromDict(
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

func (p QueryFacetsResult) Pointer() *QueryFacetsResult {
	return &p
}

type QueryTimeseriesResult struct {
	Items              []TimeseriesPoint    `json:"items"`
	TimeseriesMetadata *TimeseriesMetadata  `json:"timeseriesMetadata"`
	NextPageToken      *string              `json:"nextPageToken"`
	Metadata           *core.ResultMetadata `json:"metadata"`
}

type QueryTimeseriesAsyncResult struct {
	result *QueryTimeseriesResult
	err    error
}

func NewQueryTimeseriesResultFromJson(data string) QueryTimeseriesResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewQueryTimeseriesResultFromDict(dict)
}

func NewQueryTimeseriesResultFromDict(data map[string]interface{}) QueryTimeseriesResult {
	return QueryTimeseriesResult{
		Items: func() []TimeseriesPoint {
			if data["items"] == nil {
				return nil
			}
			return CastTimeseriesPoints(core.CastArray(data["items"]))
		}(),
		TimeseriesMetadata: func() *TimeseriesMetadata {
			v, ok := data["timeseriesMetadata"]
			if !ok || v == nil {
				return nil
			}
			return NewTimeseriesMetadataFromDict(core.CastMap(data["timeseriesMetadata"])).Pointer()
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

func (p QueryTimeseriesResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"items": CastTimeseriesPointsFromDict(
			p.Items,
		),
		"timeseriesMetadata": func() map[string]interface{} {
			if p.TimeseriesMetadata == nil {
				return nil
			}
			return p.TimeseriesMetadata.ToDict()
		}(),
		"nextPageToken": p.NextPageToken,
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p QueryTimeseriesResult) Pointer() *QueryTimeseriesResult {
	return &p
}

type GetTraceResult struct {
	Trace             *Trace               `json:"trace"`
	Parallels         []Trace              `json:"parallels"`
	ParallelTruncated *bool                `json:"parallelTruncated"`
	Metadata          *core.ResultMetadata `json:"metadata"`
}

type GetTraceAsyncResult struct {
	result *GetTraceResult
	err    error
}

func NewGetTraceResultFromJson(data string) GetTraceResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewGetTraceResultFromDict(dict)
}

func NewGetTraceResultFromDict(data map[string]interface{}) GetTraceResult {
	return GetTraceResult{
		Trace: func() *Trace {
			v, ok := data["trace"]
			if !ok || v == nil {
				return nil
			}
			return NewTraceFromDict(core.CastMap(data["trace"])).Pointer()
		}(),
		Parallels: func() []Trace {
			if data["parallels"] == nil {
				return nil
			}
			return CastTraces(core.CastArray(data["parallels"]))
		}(),
		ParallelTruncated: func() *bool {
			v, ok := data["parallelTruncated"]
			if !ok || v == nil {
				return nil
			}
			return core.CastBool(data["parallelTruncated"])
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

func (p GetTraceResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"trace": func() map[string]interface{} {
			if p.Trace == nil {
				return nil
			}
			return p.Trace.ToDict()
		}(),
		"parallels": CastTracesFromDict(
			p.Parallels,
		),
		"parallelTruncated": p.ParallelTruncated,
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p GetTraceResult) Pointer() *GetTraceResult {
	return &p
}

type QueryMetricsTimeseriesResult struct {
	Items              []TimeseriesPoint    `json:"items"`
	TimeseriesMetadata *TimeseriesMetadata  `json:"timeseriesMetadata"`
	Metadata           *core.ResultMetadata `json:"metadata"`
}

type QueryMetricsTimeseriesAsyncResult struct {
	result *QueryMetricsTimeseriesResult
	err    error
}

func NewQueryMetricsTimeseriesResultFromJson(data string) QueryMetricsTimeseriesResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewQueryMetricsTimeseriesResultFromDict(dict)
}

func NewQueryMetricsTimeseriesResultFromDict(data map[string]interface{}) QueryMetricsTimeseriesResult {
	return QueryMetricsTimeseriesResult{
		Items: func() []TimeseriesPoint {
			if data["items"] == nil {
				return nil
			}
			return CastTimeseriesPoints(core.CastArray(data["items"]))
		}(),
		TimeseriesMetadata: func() *TimeseriesMetadata {
			v, ok := data["timeseriesMetadata"]
			if !ok || v == nil {
				return nil
			}
			return NewTimeseriesMetadataFromDict(core.CastMap(data["timeseriesMetadata"])).Pointer()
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

func (p QueryMetricsTimeseriesResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"items": CastTimeseriesPointsFromDict(
			p.Items,
		),
		"timeseriesMetadata": func() map[string]interface{} {
			if p.TimeseriesMetadata == nil {
				return nil
			}
			return p.TimeseriesMetadata.ToDict()
		}(),
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p QueryMetricsTimeseriesResult) Pointer() *QueryMetricsTimeseriesResult {
	return &p
}

type DescribeMetricsResult struct {
	Items         []MetricModel        `json:"items"`
	NextPageToken *string              `json:"nextPageToken"`
	Metadata      *core.ResultMetadata `json:"metadata"`
}

type DescribeMetricsAsyncResult struct {
	result *DescribeMetricsResult
	err    error
}

func NewDescribeMetricsResultFromJson(data string) DescribeMetricsResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewDescribeMetricsResultFromDict(dict)
}

func NewDescribeMetricsResultFromDict(data map[string]interface{}) DescribeMetricsResult {
	return DescribeMetricsResult{
		Items: func() []MetricModel {
			if data["items"] == nil {
				return nil
			}
			return CastMetricModels(core.CastArray(data["items"]))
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

func (p DescribeMetricsResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"items": CastMetricModelsFromDict(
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

func (p DescribeMetricsResult) Pointer() *DescribeMetricsResult {
	return &p
}

type DescribeLabelValuesResult struct {
	Items         []Label              `json:"items"`
	NextPageToken *string              `json:"nextPageToken"`
	Metadata      *core.ResultMetadata `json:"metadata"`
}

type DescribeLabelValuesAsyncResult struct {
	result *DescribeLabelValuesResult
	err    error
}

func NewDescribeLabelValuesResultFromJson(data string) DescribeLabelValuesResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewDescribeLabelValuesResultFromDict(dict)
}

func NewDescribeLabelValuesResultFromDict(data map[string]interface{}) DescribeLabelValuesResult {
	return DescribeLabelValuesResult{
		Items: func() []Label {
			if data["items"] == nil {
				return nil
			}
			return CastLabels(core.CastArray(data["items"]))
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

func (p DescribeLabelValuesResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"items": CastLabelsFromDict(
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

func (p DescribeLabelValuesResult) Pointer() *DescribeLabelValuesResult {
	return &p
}

type QueryResourceFlowResult struct {
	Nodes    []ResourceFlowNode    `json:"nodes"`
	Links    []ResourceFlowLink    `json:"links"`
	Triggers []ResourceFlowTrigger `json:"triggers"`
	Acquired *float64              `json:"acquired"`
	Consumed *float64              `json:"consumed"`
	Units    *int64                `json:"units"`
	Metadata *core.ResultMetadata  `json:"metadata"`
}

type QueryResourceFlowAsyncResult struct {
	result *QueryResourceFlowResult
	err    error
}

func NewQueryResourceFlowResultFromJson(data string) QueryResourceFlowResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewQueryResourceFlowResultFromDict(dict)
}

func NewQueryResourceFlowResultFromDict(data map[string]interface{}) QueryResourceFlowResult {
	return QueryResourceFlowResult{
		Nodes: func() []ResourceFlowNode {
			if data["nodes"] == nil {
				return nil
			}
			return CastResourceFlowNodes(core.CastArray(data["nodes"]))
		}(),
		Links: func() []ResourceFlowLink {
			if data["links"] == nil {
				return nil
			}
			return CastResourceFlowLinks(core.CastArray(data["links"]))
		}(),
		Triggers: func() []ResourceFlowTrigger {
			if data["triggers"] == nil {
				return nil
			}
			return CastResourceFlowTriggers(core.CastArray(data["triggers"]))
		}(),
		Acquired: func() *float64 {
			v, ok := data["acquired"]
			if !ok || v == nil {
				return nil
			}
			return core.CastFloat64(data["acquired"])
		}(),
		Consumed: func() *float64 {
			v, ok := data["consumed"]
			if !ok || v == nil {
				return nil
			}
			return core.CastFloat64(data["consumed"])
		}(),
		Units: func() *int64 {
			v, ok := data["units"]
			if !ok || v == nil {
				return nil
			}
			return core.CastInt64(data["units"])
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

func (p QueryResourceFlowResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"nodes": CastResourceFlowNodesFromDict(
			p.Nodes,
		),
		"links": CastResourceFlowLinksFromDict(
			p.Links,
		),
		"triggers": CastResourceFlowTriggersFromDict(
			p.Triggers,
		),
		"acquired": p.Acquired,
		"consumed": p.Consumed,
		"units":    p.Units,
		"metadata": func() map[string]interface{} {
			if p.Metadata == nil {
				return nil
			}
			return p.Metadata.ToDict()
		}(),
	}
}

func (p QueryResourceFlowResult) Pointer() *QueryResourceFlowResult {
	return &p
}

type DescribeResourceFlowPivotsResult struct {
	Items    []ResourceFlowPivot  `json:"items"`
	Metadata *core.ResultMetadata `json:"metadata"`
}

type DescribeResourceFlowPivotsAsyncResult struct {
	result *DescribeResourceFlowPivotsResult
	err    error
}

func NewDescribeResourceFlowPivotsResultFromJson(data string) DescribeResourceFlowPivotsResult {
	dict := map[string]interface{}{}
	_ = json.Unmarshal([]byte(data), &dict)
	return NewDescribeResourceFlowPivotsResultFromDict(dict)
}

func NewDescribeResourceFlowPivotsResultFromDict(data map[string]interface{}) DescribeResourceFlowPivotsResult {
	return DescribeResourceFlowPivotsResult{
		Items: func() []ResourceFlowPivot {
			if data["items"] == nil {
				return nil
			}
			return CastResourceFlowPivots(core.CastArray(data["items"]))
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

func (p DescribeResourceFlowPivotsResult) ToDict() map[string]interface{} {
	return map[string]interface{}{
		"items": CastResourceFlowPivotsFromDict(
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

func (p DescribeResourceFlowPivotsResult) Pointer() *DescribeResourceFlowPivotsResult {
	return &p
}

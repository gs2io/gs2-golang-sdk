package serialKey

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

type AlreadyUsed struct {
}

func (p AlreadyUsed) Type() string {
	return "SerialKeyAlreadyUsed"
}

func (p AlreadyUsed) Code() string {
	return "code.status.invalid"
}

type CodeNotFound struct {
}

func (p CodeNotFound) Type() string {
	return "SerialKeyCodeNotFound"
}

func (p CodeNotFound) Code() string {
	return "code.code.notFound"
}

type TooManyFailedAttempts struct {
}

func (p TooManyFailedAttempts) Type() string {
	return "SerialKeyTooManyFailedAttempts"
}

func (p TooManyFailedAttempts) Code() string {
	return "code.failedAttempt.locked"
}

type CampaignCodeDisabled struct {
}

func (p CampaignCodeDisabled) Type() string {
	return "SerialKeyCampaignCodeDisabled"
}

func (p CampaignCodeDisabled) Code() string {
	return "code.campaignCode.disabled"
}

type NoCampaignReward struct {
}

func (p NoCampaignReward) Type() string {
	return "SerialKeyNoCampaignReward"
}

func (p NoCampaignReward) Code() string {
	return "campaign.acquireActions.empty"
}

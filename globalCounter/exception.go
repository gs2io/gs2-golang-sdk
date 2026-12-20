package globalCounter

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

type OutOfPeriod struct {
}

func (p OutOfPeriod) Type() string {
	return "GlobalCounterOutOfPeriod"
}

func (p OutOfPeriod) Code() string {
	return "globalCounter.counter.outOfPeriod"
}

type PerUserLimitExceeded struct {
}

func (p PerUserLimitExceeded) Type() string {
	return "GlobalCounterPerUserLimitExceeded"
}

func (p PerUserLimitExceeded) Code() string {
	return "globalCounter.contribution.limitExceeded"
}

type NotEnoughContribution struct {
}

func (p NotEnoughContribution) Type() string {
	return "GlobalCounterNotEnoughContribution"
}

func (p NotEnoughContribution) Code() string {
	return "globalCounter.contribution.notEnough"
}

type ThresholdNotReached struct {
}

func (p ThresholdNotReached) Type() string {
	return "GlobalCounterThresholdNotReached"
}

func (p ThresholdNotReached) Code() string {
	return "globalCounter.reward.thresholdNotReached"
}

type RewardAlreadyReceived struct {
}

func (p RewardAlreadyReceived) Type() string {
	return "GlobalCounterRewardAlreadyReceived"
}

func (p RewardAlreadyReceived) Code() string {
	return "globalCounter.reward.alreadyReceived"
}

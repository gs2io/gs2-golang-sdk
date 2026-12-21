package seasonRating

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

type SeasonNotEnded struct {
}

func (p SeasonNotEnded) Type() string {
	return "SeasonRatingSeasonNotEnded"
}

func (p SeasonNotEnded) Code() string {
	return "seasonRating.reward.seasonNotEnded"
}

type NotParticipated struct {
}

func (p NotParticipated) Type() string {
	return "SeasonRatingNotParticipated"
}

func (p NotParticipated) Code() string {
	return "seasonRating.reward.notParticipated"
}

type RewardAlreadyReceived struct {
}

func (p RewardAlreadyReceived) Type() string {
	return "SeasonRatingRewardAlreadyReceived"
}

func (p RewardAlreadyReceived) Code() string {
	return "seasonRating.reward.alreadyReceived"
}

type NoReward struct {
}

func (p NoReward) Type() string {
	return "SeasonRatingNoReward"
}

func (p NoReward) Code() string {
	return "seasonRating.reward.noReward"
}

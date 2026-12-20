package tw

import (
	"encoding/json"
	"errors"
	"net/url"
	"strings"
)

type GetUserInfoByIDsResp struct {
	Status string       `json:"status"`
	Msg    string       `json:"msg"`
	Users  []STUserInfo `json:"users"`
}

type GetUserInfoResp struct {
	Status string     `json:"status"`
	Msg    string     `json:"msg"`
	Data   STUserInfo `json:"data"`
}

type STTweetData struct {
	Tweets []STTweetInfo `json:"tweets"`
}

type GetUserLastTweetsResp struct {
	Status      string      `json:"status"`
	Code        int         `json:"code"`
	Msg         string      `json:"msg"`
	Data        STTweetData `json:"data"`
	HasNextPage bool        `json:"has_next_page"`
	NextCursor  string      `json:"next_cursor"`
}

type GetUserFollwingsResp struct {
	Followings []STFollowingInfo `json:"followings"`
}

type AdvancedSearchResp struct {
	Tweets      []STTweetInfo `json:"tweets"`
	HasNextPage bool          `json:"has_next_page"`
	NextCursor  string        `json:"next_cursor"`
}

type TwUserTool struct {
	apiKey   string
	blipbird bool
}

func NewTwUserTool(apiKey string) *TwUserTool {
	return &TwUserTool{
		apiKey: apiKey,
	}
}

// NewBlipbirdUserTool selects paid, read-only requests for this client only.
// Supply a separate Blipbird key and pass raw search text and cursors.
func NewBlipbirdUserTool(apiKey string) *TwUserTool {
	return &TwUserTool{apiKey: strings.TrimSpace(apiKey), blipbird: true}
}

// Legacy callers may already supply escaped values.
func (tut *TwUserTool) param(value string) string {
	if tut.blipbird {
		return url.QueryEscape(value)
	}
	return value
}

func (tut *TwUserTool) GetUserInfoByIDs(userIds []string) (*GetUserInfoByIDsResp, error) {
	if len(userIds) <= 0 {
		return nil, errors.New("GetUserInfoByIDs err: userIds is null")
	}
	if tut.blipbird {
		if len(userIds) > 100 {
			return nil, errors.New("userIds: at most 100 IDs per batch")
		}
		for _, id := range userIds {
			if id == "" || len(id) > 25 || strings.Trim(id, "0123456789") != "" {
				return nil, errors.New("userIds: expected a numeric ID")
			}
		}
	}
	url := "user/batch_info_by_ids?userIds=" + strings.Join(userIds, ",")
	data, err := tut.get(url)
	if err != nil {
		return nil, err
	}

	ret := &GetUserInfoByIDsResp{}
	err = json.Unmarshal(data, ret)
	if err != nil {
		return nil, err
	}

	return ret, nil
}

func (tut *TwUserTool) GetUserInfoByName(userName string) (*GetUserInfoResp, error) {
	url := "user/info?userName=" + tut.param(userName)
	data, err := tut.get(url)
	if err != nil {
		return nil, err
	}

	ret := &GetUserInfoResp{}
	err = json.Unmarshal(data, ret)
	if err != nil {
		return nil, err
	}

	return ret, nil
}

func (tut *TwUserTool) GetUserLastTweets(userID string, userName string, cursor string) (*GetUserLastTweetsResp, error) {
	if len(userID) <= 0 && len(userName) <= 0 {
		return nil, errors.New("GetUserLastTweets err: userId and userName all is null")
	}

	url := "user/last_tweets"
	if len(userID) > 0 {
		url += "?userId=" + tut.param(userID)
	} else {
		url += "?userName=" + tut.param(userName)
	}

	if len(cursor) > 0 {
		url += "&cursor=" + tut.param(cursor)
	}
	data, err := tut.get(url)
	if err != nil {
		return nil, err
	}

	ret := &GetUserLastTweetsResp{}
	err = json.Unmarshal(data, ret)
	if err != nil {
		return nil, err
	}

	return ret, nil
}

func (tut *TwUserTool) GetUserFollwings(userName string, cursor string) (*GetUserFollwingsResp, error) {
	url := "user/followings?userName=" + tut.param(userName)

	if len(cursor) > 0 {
		url += "&cursor=" + tut.param(cursor)
	}
	data, err := tut.get(url)
	if err != nil {
		return nil, err
	}

	ret := &GetUserFollwingsResp{}
	err = json.Unmarshal(data, ret)
	if err != nil {
		return nil, err
	}

	return ret, nil
}

func (tut *TwUserTool) AdvancedSearch(query string, queryType string, cursor string) (*AdvancedSearchResp, error) {
	if tut.blipbird && queryType != TW_QUERY_TYPE_LATEST && queryType != TW_QUERY_TYPE_TOP {
		return nil, errors.New("queryType: expected Latest or Top")
	}
	url := "tweet/advanced_search?query=" + tut.param(query) + "&queryType=" + queryType
	if len(cursor) > 0 {
		url += "&cursor=" + tut.param(cursor)
	}
	data, err := tut.get(url)
	if err != nil {
		return nil, err
	}

	ret := &AdvancedSearchResp{}
	err = json.Unmarshal(data, ret)
	if err != nil {
		return nil, err
	}

	return ret, nil
}

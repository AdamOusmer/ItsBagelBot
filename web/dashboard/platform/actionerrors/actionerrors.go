// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package actionerrors

import (
	"reflect"
	"regexp"

	"ItsBagelBot/web/console/kit"
)

type messageKey string

var keys = map[string]messageKey{
	"This account already has Premium coverage. Subscribing again is blocked while the current prize or plan is being reconciled.": "serverErrors.premiumAlreadyHeld",
	"This account has a Tebex subscription that may still charge. Open Manage subscription to check or cancel it.":                 "serverErrors.subscriptionStillRunning",
	"Too many test runs. Each one calls the real API. Wait about 10 seconds and try again.":                                        "serverErrors.fetchRate",
	"Fix the highlighted fields first.":                        "serverErrors.fixFields",
	"The fetch service did not answer. Try again in a moment.": "serverErrors.fetchService",
	"Invalid input.":    "serverErrors.invalidInput",
	"Invalid counter.":  "serverErrors.invalidCounter",
	"Invalid timer.":    "serverErrors.invalidTimer",
	"Invalid settings.": "serverErrors.invalidSettings",
	"missing timer id":  "serverErrors.timerId",
	"missing reward id": "serverErrors.rewardId",
	"failed":            "serverErrors.failed",

	"Could not create link.":                                     "serverErrors.createLink",
	"Could not update link.":                                     "serverErrors.updateLink",
	"Could not revoke link.":                                     "serverErrors.revokeLink",
	"Could not leave dashboard.":                                 "serverErrors.leaveDashboard",
	"Label is required.":                                         "serverErrors.keyLabelRequired",
	"Label must be at most 32 characters.":                       "serverErrors.keyLabelLength",
	"Key value is required.":                                     "serverErrors.keyValueRequired",
	"Nothing could be imported from that source.":                "serverErrors.importEmpty",
	"Not signed in.":                                             "serverErrors.notSignedIn",
	"Not allowed.":                                               "serverErrors.notAllowed",
	"Unknown module.":                                            "serverErrors.unknownModule",
	"Unknown module":                                             "serverErrors.unknownModule",
	"Premium only while in beta.":                                "serverErrors.premiumOnly",
	"Invalid patch.":                                             "serverErrors.invalidPatch",
	"Could not save the quote.":                                  "serverErrors.quoteSave",
	"Could not update the quote.":                                "serverErrors.quoteUpdate",
	"Could not delete the quote.":                                "serverErrors.quoteDelete",
	"Invalid quote number.":                                      "serverErrors.quoteNumber",
	"Choose a valid quote date.":                                 "serverErrors.quoteDate",
	"Could not update. Try again in a moment.":                   "serverErrors.updateRetry",
	"Could not delete account.":                                  "serverErrors.deleteAccount",
	"Only the account owner can do that.":                        "serverErrors.ownerOnly",
	"Accept the agreement.":                                      "serverErrors.acceptAgreement",
	"Choose a setup.":                                            "serverErrors.chooseSetup",
	"Sign in to finish setup.":                                   "serverErrors.signInToFinish",
	"Only the channel owner can finish setup.":                   "serverErrors.ownerFinishSetup",
	"Pick at least one section.":                                 "serverErrors.pickSection",
	"Missing grant.":                                             "serverErrors.missingGrant",
	"Missing token.":                                             "serverErrors.missingToken",
	"Missing dashboard.":                                         "serverErrors.missingDashboard",
	"Missing device.":                                            "serverErrors.missingDevice",
	"Could not revoke that device.":                              "serverErrors.deviceRevoke",
	"Could not revoke your devices.":                             "serverErrors.devicesRevokeAll",
	"This command has no editable reply.":                        "serverErrors.noEditableReply",
	"Unknown built-in command.":                                  "serverErrors.unknownBuiltin",
	"Subscriptions are not available right now.":                 "serverErrors.subscriptionsUnavailable",
	"Subscription management is not available right now.":        "serverErrors.subscriptionManagementUnavailable",
	"You do not have access to manage billing.":                  "serverErrors.billingOwnerOnly",
	"Enter the Twitch username to gift to.":                      "serverErrors.giftUsername",
	"That does not look like a Twitch username.":                 "serverErrors.giftUsernameShape",
	"Could not verify the current plan. Try again in a moment.":  "serverErrors.planVerify",
	"There is no Tebex subscription to cancel for this account.": "serverErrors.noSubscription",
	"Gifting is not available right now. Try again in a moment.": "serverErrors.giftUnavailable",
	"that user hasn't signed in to ItsBagelBot yet, so premium can't be gifted to them": "serverErrors.giftNotRegistered",
	"that account can't receive premium":                                                "serverErrors.giftNotEligible",
	"that user already has premium":                                                     "serverErrors.giftAlreadyPremium",
	"that account already has premium coverage":                                         "serverErrors.giftAlreadyPremium",
	"could not verify the recipient right now — try again in a moment":                  "serverErrors.giftLookup",
	"that is your own account — use Subscribe instead":                                  "serverErrors.giftSelf",
	"gift notes can't contain links or web addresses — please remove it and try again":  "serverErrors.giftLinks",
	"user checkout already in progress":                                                 "serverErrors.checkoutInProgress",
	"could not verify premium coverage":                                                 "serverErrors.giftUnavailable",
	"could not serialize premium coverage check":                                        "serverErrors.giftUnavailable",
	"premium coverage guard unavailable":                                                "serverErrors.giftUnavailable",
	"checkout is unavailable right now":                                                 "serverErrors.giftUnavailable",
	"Too many import attempts. Wait a minute and try again.":                            "serverErrors.importRate",
	"The parsed import is too large to verify.":                                         "serverErrors.importTooLarge",
	"The parsed import could not be decoded. Run the preview again.":                    "serverErrors.importDecode",
	"That file is too large. Exported bot configs should be well under 20 MB.":          "serverErrors.fileTooLarge",
	"Could not read that file.":                                                         "serverErrors.fileRead",
	"That recipe file is too large.":                                                    "serverErrors.flowFileTooLarge",
	"Pick a source to import from.":                                                     "serverErrors.importSource",
	"The importer service did not answer. Try again in a moment.":                       "serverErrors.importService",
	"Nothing selected to import.":                                                       "serverErrors.importNothing",
	"The selection could not be decoded. Run the preview again.":                        "serverErrors.importSelection",
	"Could not seal the key.":                                                           "serverErrors.sealKey",
	"Could not delete the key.":                                                         "serverErrors.deleteKey",
	"Could not update.":                                                                 "serverErrors.updateFailed",
	"id required":                                                                       "serverErrors.idRequired",
	"Enter a quote to save.":                                                            "serverErrors.quoteText",
	"Gift notes can't contain links or web addresses. Please remove it and try again.":  "serverErrors.giftLinks",
	"Not found":                                          "serverErrors.notFound",
	"Invalid request.":                                   "serverErrors.invalidRequest",
	"Invalid reward.":                                    "serverErrors.invalidReward",
	"Enter your Govee API key.":                          "serverErrors.goveeKey",
	"Pick a light first.":                                "serverErrors.pickLight",
	"Title is required (max 45 characters).":             "serverErrors.rewardTitle",
	"Response is required.":                              "serverErrors.responseRequired",
	"Response cannot contain control characters.":        "serverErrors.responseControl",
	"Cooldown must be a whole number of seconds.":        "serverErrors.cooldownWhole",
	"User restriction must be a numeric Twitch user id.": "serverErrors.userIdNumeric",
	"Enter a valid point cost.":                          "serverErrors.pointCost",
	"Pick a valid colour.":                               "serverErrors.colour",
	"missing_scope":                                      "serverErrors.rewardScope",
	"reward_failed":                                      "serverErrors.rewardFailed",
	"duplicate_title":                                    "channelpoints.toastDuplicateTitle",
	"not_affiliate":                                      "channelpoints.toastNotAffiliate",
}

type validationRule struct {
	pattern    *regexp.Regexp
	key        string
	parameters []string
}

func rule(pattern, key string, parameters ...string) validationRule {
	return validationRule{pattern: regexp.MustCompile(pattern), key: key, parameters: parameters}
}

var validationRules = []validationRule{
	rule(`^Command name is required\.$`, "commandNameRequired"),
	rule(`^Command name must be at most (\d+) characters\.$`, "commandNameMax", "max"),
	rule(`^Command name cannot contain spaces\.$`, "commandNameSpaces"),
	rule(`^Command name only carries the "!" in chat\. Leave it out here\.$`, "commandNameBang"),
	rule(`^Alternate name "([\s\S]*)" is required\.$`, "alternateNameRequired", "name"),
	rule(`^Alternate name "([\s\S]*)" must be at most (\d+) characters\.$`, "alternateNameMax", "name", "max"),
	rule(`^Alternate name "([\s\S]*)" cannot contain spaces\.$`, "alternateNameSpaces", "name"),
	rule(`^Alternate name "([\s\S]*)" only carries the "!" in chat\. Leave it out here\.$`, "alternateNameBang", "name"),
	rule(`^"([\s\S]*)" is already the command's own name\.$`, "aliasOwnName", "name"),
	rule(`^"([\s\S]*)" is listed twice\.$`, "aliasDuplicate", "name"),
	rule(`^Response is required\.$`, "responseRequired"),
	rule(`^Response can be at most (\d+) lines\. Each line is sent as its own chat message\.$`, "responseLinesMax", "max"),
	rule(`^Each line must be at most (\d+) characters\.$`, "responseCharsMax", "max"),
	rule(`^Response cannot contain control characters\.$`, "responseControlChars"),
	rule(`^A response can reference at most (\d+) different fetched values `+regexp.QuoteMeta("({urlfetch:…})")+`\.$`, "responseFetchMax", "max"),
	rule(`^Cooldown must be between 0 and (\d+) seconds\.$`, "cooldownRange", "max"),
	rule(`^Cooldown must be a whole number of seconds\.$`, "cooldownInteger"),
	rule(`^User restriction must be a numeric Twitch user id\.$`, "userIdNumeric"),
	rule(`^Definition name is required\.$`, "definitionNameRequired"),
	rule(`^Definition name must be at most (\d+) characters\.$`, "definitionNameMax", "max"),
	rule(`^Use lower-case letters, digits and underscores only\.$`, "definitionNameCharset"),
	rule(`^URL is required\.$`, "urlRequired"),
	rule(`^URL must be at most (\d+) characters\.$`, "urlMax", "max"),
	rule(`^URL must start with https://$`, "urlHttps"),
	rule(`^URL must point at a public https host\.$`, "urlPublic"),
	rule(`^Pick plain or json\.$`, "fetchKind"),
	rule(`^A plain fetch reads the whole body\. Clear the path or switch to json\.$`, "plainPath"),
	rule(`^Path can be at most (\d+) segments deep\.$`, "pathDepth", "max"),
	rule(`^"([\s\S]*)" cannot be used as a path segment: letters, digits, "-" and "_" only\.$`, "pathSegment", "segment"),
	rule(`^Key label must be at most (\d+) characters\.$`, "keyLabelMax", "max"),
	rule(`^A data source named "([\s\S]*)" already exists\.$`, "fetchExists", "name"),
	rule(`^At most (\d+) data sources per channel\.$`, "fetchLimit", "max"),
}

var replyTooLong = regexp.MustCompile(`^Reply is too long \(max (\d+)(?: characters)?\)\.$`)

func translateValidation(catalog *kit.Catalog, locale kit.Locale, message string) string {
	for _, candidate := range validationRules {
		match := candidate.pattern.FindStringSubmatch(message)
		if match == nil {
			continue
		}
		params := make(map[string]string, len(candidate.parameters))
		for index, name := range candidate.parameters {
			params[name] = match[index+1]
		}
		return catalog.Translate(locale, "validation."+candidate.key, params)
	}
	return message
}

func lookup(catalog *kit.Catalog, locale kit.Locale, key string, params map[string]string) (string, bool) {
	value := catalog.Translate(locale, key, params)
	return value, value != key
}

func stringMap(raw any) (map[string]string, bool) {
	if fields, ok := raw.(map[string]string); ok {
		return fields, true
	}
	v := reflect.ValueOf(raw)
	if !v.IsValid() || v.Kind() != reflect.Map {
		return nil, false
	}
	if v.Type().Key().Kind() != reflect.String || v.Type().Elem().Kind() != reflect.String {
		return nil, false
	}
	out := make(map[string]string, v.Len())
	iter := v.MapRange()
	for iter.Next() {
		out[iter.Key().String()] = iter.Value().String()
	}
	return out, true
}

func TranslateBody(catalog *kit.Catalog, locale kit.Locale, body map[string]any) map[string]any {
	result := make(map[string]any, len(body))
	for key, value := range body {
		result[key] = value
	}
	if message, ok := body["error"].(string); ok {
		result["error"] = Translate(catalog, locale, message)
	}
	if fields, ok := stringMap(body["errors"]); ok {
		translatedFields := make(map[string]string, len(fields))
		for field, message := range fields {
			translatedFields[field] = Translate(catalog, locale, message)
		}
		result["errors"] = translatedFields
	}
	return result
}

func Translate(catalog *kit.Catalog, locale kit.Locale, fallback string) string {
	if validation := translateValidation(catalog, locale, fallback); validation != fallback {
		return validation
	}
	if match := replyTooLong.FindStringSubmatch(fallback); match != nil {
		if value, ok := lookup(catalog, locale, "serverErrors.replyTooLong", map[string]string{"max": match[1]}); ok {
			return value
		}
		return fallback
	}
	key, known := keys[fallback]
	if !known {
		return fallback
	}
	if value, ok := lookup(catalog, locale, string(key), nil); ok {
		return value
	}
	return fallback
}

package skill

const (
	codeSyncMissingPayload = "skill.sync_payload_missing"
	codeSyncIncomplete     = "skill.sync_incomplete"
	codeSyncReceipt        = "skill.sync_receipt"
	codeSyncUnknownData    = "skill.sync_unknown_data"
	codeSyncStageChanged   = "skill.sync_stage_changed"
	stagePayloadPathParts  = 2

	messageSyncMissingPayload = "Selected skill payload is missing and cannot be staged offline."
	messageSyncIncomplete     = "Selected skill declaration lacks complete current lock and payload evidence."
	messageSyncReceipt        = "Skill profile staging receipt is missing, foreign or does not match the selected stage context."
	messageSyncUnknownData    = "Skill profile staging contains unknown, extra or unsupported data."
	messageSyncStageChanged   = "Staged profile skill payload does not match its derived ownership receipt."

	fixSyncMissingPayload = "Restore the local source tree or run chameleon skill install --locked for the declared remote payload."
	fixSyncIncomplete     = "Repair the declaration, lock or payload explicitly before syncing the selected profile."
	fixSyncReceipt        = "Remove or restore the derived profile staging receipt explicitly before syncing."
	fixSyncUnknownData    = "Remove unknown staged data explicitly before syncing the selected profile."
	fixSyncStageChanged   = "Remove or restore the altered staged skill files explicitly before syncing."
)

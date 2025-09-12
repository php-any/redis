package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewClientClass() data.ClassStmt {
	return &ClientClass{
		source:                       nil,
		vDim:                         &ClientVDimMethod{source: nil},
		tDigestTrimmedMean:           &ClientTDigestTrimmedMeanMethod{source: nil},
		commandGetKeys:               &ClientCommandGetKeysMethod{source: nil},
		fTTagVals:                    &ClientFTTagValsMethod{source: nil},
		tSAlter:                      &ClientTSAlterMethod{source: nil},
		cFMExists:                    &ClientCFMExistsMethod{source: nil},
		cFExists:                     &ClientCFExistsMethod{source: nil},
		zRangeWithScores:             &ClientZRangeWithScoresMethod{source: nil},
		jSONSet:                      &ClientJSONSetMethod{source: nil},
		cFAddNX:                      &ClientCFAddNXMethod{source: nil},
		zDiffStore:                   &ClientZDiffStoreMethod{source: nil},
		zAdd:                         &ClientZAddMethod{source: nil},
		zAddArgs:                     &ClientZAddArgsMethod{source: nil},
		cMSInfo:                      &ClientCMSInfoMethod{source: nil},
		commandGetKeysAndFlags:       &ClientCommandGetKeysAndFlagsMethod{source: nil},
		tSCreateRuleWithArgs:         &ClientTSCreateRuleWithArgsMethod{source: nil},
		zDiffWithScores:              &ClientZDiffWithScoresMethod{source: nil},
		sort:                         &ClientSortMethod{source: nil},
		tSCreateWithArgs:             &ClientTSCreateWithArgsMethod{source: nil},
		vEmb:                         &ClientVEmbMethod{source: nil},
		pTTL:                         &ClientPTTLMethod{source: nil},
		pubSubShardChannels:          &ClientPubSubShardChannelsMethod{source: nil},
		getBit:                       &ClientGetBitMethod{source: nil},
		tSInfoWithArgs:               &ClientTSInfoWithArgsMethod{source: nil},
		tDigestRevRank:               &ClientTDigestRevRankMethod{source: nil},
		scriptKill:                   &ClientScriptKillMethod{source: nil},
		xAck:                         &ClientXAckMethod{source: nil},
		waitAOF:                      &ClientWaitAOFMethod{source: nil},
		newAggregateBuilder:          &ClientNewAggregateBuilderMethod{source: nil},
		sDiff:                        &ClientSDiffMethod{source: nil},
		zLexCount:                    &ClientZLexCountMethod{source: nil},
		aCLCat:                       &ClientACLCatMethod{source: nil},
		xGroupSetID:                  &ClientXGroupSetIDMethod{source: nil},
		lSet:                         &ClientLSetMethod{source: nil},
		wait:                         &ClientWaitMethod{source: nil},
		fCallRo:                      &ClientFCallRoMethod{source: nil},
		sMembers:                     &ClientSMembersMethod{source: nil},
		jSONGet:                      &ClientJSONGetMethod{source: nil},
		xAckDel:                      &ClientXAckDelMethod{source: nil},
		jSONMSet:                     &ClientJSONMSetMethod{source: nil},
		zRemRangeByRank:              &ClientZRemRangeByRankMethod{source: nil},
		pSubscribe:                   &ClientPSubscribeMethod{source: nil},
		jSONArrLen:                   &ClientJSONArrLenMethod{source: nil},
		fTAliasAdd:                   &ClientFTAliasAddMethod{source: nil},
		cMSInitByProb:                &ClientCMSInitByProbMethod{source: nil},
		rPopCount:                    &ClientRPopCountMethod{source: nil},
		hGet:                         &ClientHGetMethod{source: nil},
		zAddNX:                       &ClientZAddNXMethod{source: nil},
		command:                      &ClientCommandMethod{source: nil},
		zRevRange:                    &ClientZRevRangeMethod{source: nil},
		clusterSlots:                 &ClientClusterSlotsMethod{source: nil},
		geoRadiusByMember:            &ClientGeoRadiusByMemberMethod{source: nil},
		incrByFloat:                  &ClientIncrByFloatMethod{source: nil},
		xClaim:                       &ClientXClaimMethod{source: nil},
		xTrimMinID:                   &ClientXTrimMinIDMethod{source: nil},
		zRevRangeWithScores:          &ClientZRevRangeWithScoresMethod{source: nil},
		setEx:                        &ClientSetExMethod{source: nil},
		incrBy:                       &ClientIncrByMethod{source: nil},
		bFMExists:                    &ClientBFMExistsMethod{source: nil},
		cFReserveWithArgs:            &ClientCFReserveWithArgsMethod{source: nil},
		hStrLen:                      &ClientHStrLenMethod{source: nil},
		bFInfoCapacity:               &ClientBFInfoCapacityMethod{source: nil},
		xPendingExt:                  &ClientXPendingExtMethod{source: nil},
		hSet:                         &ClientHSetMethod{source: nil},
		cFDel:                        &ClientCFDelMethod{source: nil},
		dump:                         &ClientDumpMethod{source: nil},
		incr:                         &ClientIncrMethod{source: nil},
		jSONObjKeys:                  &ClientJSONObjKeysMethod{source: nil},
		fTDropIndex:                  &ClientFTDropIndexMethod{source: nil},
		bgRewriteAOF:                 &ClientBgRewriteAOFMethod{source: nil},
		randomKey:                    &ClientRandomKeyMethod{source: nil},
		clusterForget:                &ClientClusterForgetMethod{source: nil},
		zAddArgsIncr:                 &ClientZAddArgsIncrMethod{source: nil},
		unlink:                       &ClientUnlinkMethod{source: nil},
		shutdown:                     &ClientShutdownMethod{source: nil},
		vSimWithArgs:                 &ClientVSimWithArgsMethod{source: nil},
		tSIncrBy:                     &ClientTSIncrByMethod{source: nil},
		addHook:                      &ClientAddHookMethod{source: nil},
		jSONMSetArgs:                 &ClientJSONMSetArgsMethod{source: nil},
		tSMGet:                       &ClientTSMGetMethod{source: nil},
		functionRestore:              &ClientFunctionRestoreMethod{source: nil},
		ping:                         &ClientPingMethod{source: nil},
		sSubscribe:                   &ClientSSubscribeMethod{source: nil},
		scriptLoad:                   &ClientScriptLoadMethod{source: nil},
		cFInfo:                       &ClientCFInfoMethod{source: nil},
		zRevRank:                     &ClientZRevRankMethod{source: nil},
		migrate:                      &ClientMigrateMethod{source: nil},
		clusterReplicate:             &ClientClusterReplicateMethod{source: nil},
		zRangeArgs:                   &ClientZRangeArgsMethod{source: nil},
		fTSynDump:                    &ClientFTSynDumpMethod{source: nil},
		bFCard:                       &ClientBFCardMethod{source: nil},
		tDigestCreate:                &ClientTDigestCreateMethod{source: nil},
		jSONArrPop:                   &ClientJSONArrPopMethod{source: nil},
		pipeline:                     &ClientPipelineMethod{source: nil},
		bFInfoItems:                  &ClientBFInfoItemsMethod{source: nil},
		zInterWithScores:             &ClientZInterWithScoresMethod{source: nil},
		geoRadiusByMemberStore:       &ClientGeoRadiusByMemberStoreMethod{source: nil},
		zRemRangeByScore:             &ClientZRemRangeByScoreMethod{source: nil},
		getDel:                       &ClientGetDelMethod{source: nil},
		clusterMeet:                  &ClientClusterMeetMethod{source: nil},
		topKReserve:                  &ClientTopKReserveMethod{source: nil},
		bLPop:                        &ClientBLPopMethod{source: nil},
		xRange:                       &ClientXRangeMethod{source: nil},
		sMIsMember:                   &ClientSMIsMemberMethod{source: nil},
		xDel:                         &ClientXDelMethod{source: nil},
		expireTime:                   &ClientExpireTimeMethod{source: nil},
		clusterShards:                &ClientClusterShardsMethod{source: nil},
		vGetAttr:                     &ClientVGetAttrMethod{source: nil},
		clusterKeySlot:               &ClientClusterKeySlotMethod{source: nil},
		readWrite:                    &ClientReadWriteMethod{source: nil},
		fTCursorDel:                  &ClientFTCursorDelMethod{source: nil},
		fTSynUpdate:                  &ClientFTSynUpdateMethod{source: nil},
		flushDB:                      &ClientFlushDBMethod{source: nil},
		xGroupCreateConsumer:         &ClientXGroupCreateConsumerMethod{source: nil},
		renameNX:                     &ClientRenameNXMethod{source: nil},
		hSetNX:                       &ClientHSetNXMethod{source: nil},
		bitOpOne:                     &ClientBitOpOneMethod{source: nil},
		clientKillByFilter:           &ClientClientKillByFilterMethod{source: nil},
		getEx:                        &ClientGetExMethod{source: nil},
		zInterStore:                  &ClientZInterStoreMethod{source: nil},
		tSDel:                        &ClientTSDelMethod{source: nil},
		vAdd:                         &ClientVAddMethod{source: nil},
		zRem:                         &ClientZRemMethod{source: nil},
		slowLogGet:                   &ClientSlowLogGetMethod{source: nil},
		lPosCount:                    &ClientLPosCountMethod{source: nil},
		zAddLT:                       &ClientZAddLTMethod{source: nil},
		set:                          &ClientSetMethod{source: nil},
		objectEncoding:               &ClientObjectEncodingMethod{source: nil},
		hPTTL:                        &ClientHPTTLMethod{source: nil},
		commandList:                  &ClientCommandListMethod{source: nil},
		zMPop:                        &ClientZMPopMethod{source: nil},
		zUnion:                       &ClientZUnionMethod{source: nil},
		jSONArrAppend:                &ClientJSONArrAppendMethod{source: nil},
		subscribe:                    &ClientSubscribeMethod{source: nil},
		zRandMemberWithScores:        &ClientZRandMemberWithScoresMethod{source: nil},
		scanType:                     &ClientScanTypeMethod{source: nil},
		aCLDelUser:                   &ClientACLDelUserMethod{source: nil},
		clusterMyShardID:             &ClientClusterMyShardIDMethod{source: nil},
		time:                         &ClientTimeMethod{source: nil},
		tDigestByRank:                &ClientTDigestByRankMethod{source: nil},
		bitOpXor:                     &ClientBitOpXorMethod{source: nil},
		bitOpAndOr:                   &ClientBitOpAndOrMethod{source: nil},
		vLinksWithScores:             &ClientVLinksWithScoresMethod{source: nil},
		newAliasBuilder:              &ClientNewAliasBuilderMethod{source: nil},
		clusterLinks:                 &ClientClusterLinksMethod{source: nil},
		xRevRangeN:                   &ClientXRevRangeNMethod{source: nil},
		xTrimMaxLenApprox:            &ClientXTrimMaxLenApproxMethod{source: nil},
		hExpire:                      &ClientHExpireMethod{source: nil},
		lRem:                         &ClientLRemMethod{source: nil},
		tSAdd:                        &ClientTSAddMethod{source: nil},
		hExists:                      &ClientHExistsMethod{source: nil},
		lInsertBefore:                &ClientLInsertBeforeMethod{source: nil},
		hIncrByFloat:                 &ClientHIncrByFloatMethod{source: nil},
		topKIncrBy:                   &ClientTopKIncrByMethod{source: nil},
		tSRevRangeWithArgs:           &ClientTSRevRangeWithArgsMethod{source: nil},
		tSIncrByWithArgs:             &ClientTSIncrByWithArgsMethod{source: nil},
		clientInfo:                   &ClientClientInfoMethod{source: nil},
		newTagValsBuilder:            &ClientNewTagValsBuilderMethod{source: nil},
		topKInfo:                     &ClientTopKInfoMethod{source: nil},
		geoDist:                      &ClientGeoDistMethod{source: nil},
		bFInfoArg:                    &ClientBFInfoArgMethod{source: nil},
		jSONGetWithArgs:              &ClientJSONGetWithArgsMethod{source: nil},
		tSAddWithArgs:                &ClientTSAddWithArgsMethod{source: nil},
		clusterInfo:                  &ClientClusterInfoMethod{source: nil},
		hRandField:                   &ClientHRandFieldMethod{source: nil},
		bFReserve:                    &ClientBFReserveMethod{source: nil},
		zMScore:                      &ClientZMScoreMethod{source: nil},
		hExpireAt:                    &ClientHExpireAtMethod{source: nil},
		tDigestInfo:                  &ClientTDigestInfoMethod{source: nil},
		copy:                         &ClientCopyMethod{source: nil},
		bRPop:                        &ClientBRPopMethod{source: nil},
		slaveOf:                      &ClientSlaveOfMethod{source: nil},
		fTAliasDel:                   &ClientFTAliasDelMethod{source: nil},
		pFAdd:                        &ClientPFAddMethod{source: nil},
		hSetEXWithArgs:               &ClientHSetEXWithArgsMethod{source: nil},
		functionLoad:                 &ClientFunctionLoadMethod{source: nil},
		lPush:                        &ClientLPushMethod{source: nil},
		configRewrite:                &ClientConfigRewriteMethod{source: nil},
		bFInfo:                       &ClientBFInfoMethod{source: nil},
		hPExpireWithArgs:             &ClientHPExpireWithArgsMethod{source: nil},
		fTAggregate:                  &ClientFTAggregateMethod{source: nil},
		expireAt:                     &ClientExpireAtMethod{source: nil},
		hGetEXWithArgs:               &ClientHGetEXWithArgsMethod{source: nil},
		vAddWithArgs:                 &ClientVAddWithArgsMethod{source: nil},
		zRandMember:                  &ClientZRandMemberMethod{source: nil},
		vCard:                        &ClientVCardMethod{source: nil},
		scriptFlush:                  &ClientScriptFlushMethod{source: nil},
		tSGetWithArgs:                &ClientTSGetWithArgsMethod{source: nil},
		geoAdd:                       &ClientGeoAddMethod{source: nil},
		sInter:                       &ClientSInterMethod{source: nil},
		topKReserveWithOptions:       &ClientTopKReserveWithOptionsMethod{source: nil},
		lInsertAfter:                 &ClientLInsertAfterMethod{source: nil},
		rPop:                         &ClientRPopMethod{source: nil},
		newExplainBuilder:            &ClientNewExplainBuilderMethod{source: nil},
		zScore:                       &ClientZScoreMethod{source: nil},
		jSONToggle:                   &ClientJSONToggleMethod{source: nil},
		jSONDebugMemory:              &ClientJSONDebugMemoryMethod{source: nil},
		tSMGetWithArgs:               &ClientTSMGetWithArgsMethod{source: nil},
		append:                       &ClientAppendMethod{source: nil},
		clusterSaveConfig:            &ClientClusterSaveConfigMethod{source: nil},
		fTExplainWithArgs:            &ClientFTExplainWithArgsMethod{source: nil},
		expireGT:                     &ClientExpireGTMethod{source: nil},
		cMSInitByDim:                 &ClientCMSInitByDimMethod{source: nil},
		bgSave:                       &ClientBgSaveMethod{source: nil},
		monitor:                      &ClientMonitorMethod{source: nil},
		bFScanDump:                   &ClientBFScanDumpMethod{source: nil},
		functionDump:                 &ClientFunctionDumpMethod{source: nil},
		touch:                        &ClientTouchMethod{source: nil},
		functionFlush:                &ClientFunctionFlushMethod{source: nil},
		lPop:                         &ClientLPopMethod{source: nil},
		hPExpireTime:                 &ClientHPExpireTimeMethod{source: nil},
		clusterAddSlots:              &ClientClusterAddSlotsMethod{source: nil},
		xClaimJustID:                 &ClientXClaimJustIDMethod{source: nil},
		fTDictDel:                    &ClientFTDictDelMethod{source: nil},
		bZPopMax:                     &ClientBZPopMaxMethod{source: nil},
		persist:                      &ClientPersistMethod{source: nil},
		xInfoConsumers:               &ClientXInfoConsumersMethod{source: nil},
		bFInsert:                     &ClientBFInsertMethod{source: nil},
		clusterAddSlotsRange:         &ClientClusterAddSlotsRangeMethod{source: nil},
		hExpireAtWithArgs:            &ClientHExpireAtWithArgsMethod{source: nil},
		functionList:                 &ClientFunctionListMethod{source: nil},
		tDigestMerge:                 &ClientTDigestMergeMethod{source: nil},
		tSMRevRangeWithArgs:          &ClientTSMRevRangeWithArgsMethod{source: nil},
		lPushX:                       &ClientLPushXMethod{source: nil},
		objectRefCount:               &ClientObjectRefCountMethod{source: nil},
		fTSpellCheck:                 &ClientFTSpellCheckMethod{source: nil},
		fCall:                        &ClientFCallMethod{source: nil},
		bitCount:                     &ClientBitCountMethod{source: nil},
		aCLSetUser:                   &ClientACLSetUserMethod{source: nil},
		aCLLog:                       &ClientACLLogMethod{source: nil},
		fTDictDump:                   &ClientFTDictDumpMethod{source: nil},
		lRange:                       &ClientLRangeMethod{source: nil},
		topKList:                     &ClientTopKListMethod{source: nil},
		vSimWithScores:               &ClientVSimWithScoresMethod{source: nil},
		watch:                        &ClientWatchMethod{source: nil},
		restoreReplace:               &ClientRestoreReplaceMethod{source: nil},
		moduleLoadex:                 &ClientModuleLoadexMethod{source: nil},
		bZPopMin:                     &ClientBZPopMinMethod{source: nil},
		geoSearch:                    &ClientGeoSearchMethod{source: nil},
		lIndex:                       &ClientLIndexMethod{source: nil},
		cFInsert:                     &ClientCFInsertMethod{source: nil},
		hLen:                         &ClientHLenMethod{source: nil},
		hScan:                        &ClientHScanMethod{source: nil},
		expireXX:                     &ClientExpireXXMethod{source: nil},
		functionStats:                &ClientFunctionStatsMethod{source: nil},
		zUnionWithScores:             &ClientZUnionWithScoresMethod{source: nil},
		process:                      &ClientProcessMethod{source: nil},
		sRem:                         &ClientSRemMethod{source: nil},
		shutdownNoSave:               &ClientShutdownNoSaveMethod{source: nil},
		setBit:                       &ClientSetBitMethod{source: nil},
		vRem:                         &ClientVRemMethod{source: nil},
		fTConfigSet:                  &ClientFTConfigSetMethod{source: nil},
		topKListWithCount:            &ClientTopKListWithCountMethod{source: nil},
		rename:                       &ClientRenameMethod{source: nil},
		bitPos:                       &ClientBitPosMethod{source: nil},
		clientUnblock:                &ClientClientUnblockMethod{source: nil},
		clientGetName:                &ClientClientGetNameMethod{source: nil},
		_type:                        &ClientTypeMethod{source: nil},
		zUnionStore:                  &ClientZUnionStoreMethod{source: nil},
		tDigestReset:                 &ClientTDigestResetMethod{source: nil},
		decr:                         &ClientDecrMethod{source: nil},
		sScan:                        &ClientSScanMethod{source: nil},
		zRangeByLex:                  &ClientZRangeByLexMethod{source: nil},
		clusterResetHard:             &ClientClusterResetHardMethod{source: nil},
		dBSize:                       &ClientDBSizeMethod{source: nil},
		vClearAttributes:             &ClientVClearAttributesMethod{source: nil},
		bFInfoExpansion:              &ClientBFInfoExpansionMethod{source: nil},
		bFReserveExpansion:           &ClientBFReserveExpansionMethod{source: nil},
		vInfo:                        &ClientVInfoMethod{source: nil},
		clusterGetKeysInSlot:         &ClientClusterGetKeysInSlotMethod{source: nil},
		tDigestAdd:                   &ClientTDigestAddMethod{source: nil},
		clientPause:                  &ClientClientPauseMethod{source: nil},
		zAddGT:                       &ClientZAddGTMethod{source: nil},
		geoPos:                       &ClientGeoPosMethod{source: nil},
		functionFlushAsync:           &ClientFunctionFlushAsyncMethod{source: nil},
		options:                      &ClientOptionsMethod{source: nil},
		sPopN:                        &ClientSPopNMethod{source: nil},
		hTTL:                         &ClientHTTLMethod{source: nil},
		geoSearchLocation:            &ClientGeoSearchLocationMethod{source: nil},
		newSearchBuilder:             &ClientNewSearchBuilderMethod{source: nil},
		hMSet:                        &ClientHMSetMethod{source: nil},
		tSInfo:                       &ClientTSInfoMethod{source: nil},
		xTrimMinIDApprox:             &ClientXTrimMinIDApproxMethod{source: nil},
		expireNX:                     &ClientExpireNXMethod{source: nil},
		fTCursorRead:                 &ClientFTCursorReadMethod{source: nil},
		xGroupCreateMkStream:         &ClientXGroupCreateMkStreamMethod{source: nil},
		cMSMergeWithWeight:           &ClientCMSMergeWithWeightMethod{source: nil},
		jSONStrAppend:                &ClientJSONStrAppendMethod{source: nil},
		clientList:                   &ClientClientListMethod{source: nil},
		geoRadius:                    &ClientGeoRadiusMethod{source: nil},
		fTDictAdd:                    &ClientFTDictAddMethod{source: nil},
		vSimWithArgsWithScores:       &ClientVSimWithArgsWithScoresMethod{source: nil},
		tSMRangeWithArgs:             &ClientTSMRangeWithArgsMethod{source: nil},
		sDiffStore:                   &ClientSDiffStoreMethod{source: nil},
		fTConfigGet:                  &ClientFTConfigGetMethod{source: nil},
		mSetNX:                       &ClientMSetNXMethod{source: nil},
		pFCount:                      &ClientPFCountMethod{source: nil},
		fTAliasUpdate:                &ClientFTAliasUpdateMethod{source: nil},
		setRange:                     &ClientSetRangeMethod{source: nil},
		keys:                         &ClientKeysMethod{source: nil},
		infoMap:                      &ClientInfoMapMethod{source: nil},
		sMove:                        &ClientSMoveMethod{source: nil},
		cFCount:                      &ClientCFCountMethod{source: nil},
		fTSearch:                     &ClientFTSearchMethod{source: nil},
		setXX:                        &ClientSetXXMethod{source: nil},
		tDigestCreateWithCompression: &ClientTDigestCreateWithCompressionMethod{source: nil},
		zRange:                       &ClientZRangeMethod{source: nil},
		hVals:                        &ClientHValsMethod{source: nil},
		hPExpire:                     &ClientHPExpireMethod{source: nil},
		sUnionStore:                  &ClientSUnionStoreMethod{source: nil},
		tSGet:                        &ClientTSGetMethod{source: nil},
		hRandFieldWithValues:         &ClientHRandFieldWithValuesMethod{source: nil},
		fT_List:                      &ClientFT_ListMethod{source: nil},
		xTrimMinIDApproxMode:         &ClientXTrimMinIDApproxModeMethod{source: nil},
		tSRangeWithArgs:              &ClientTSRangeWithArgsMethod{source: nil},
		evalRO:                       &ClientEvalROMethod{source: nil},
		pExpireTime:                  &ClientPExpireTimeMethod{source: nil},
		cFInsertNX:                   &ClientCFInsertNXMethod{source: nil},
		xLen:                         &ClientXLenMethod{source: nil},
		flushAllAsync:                &ClientFlushAllAsyncMethod{source: nil},
		hScanNoValues:                &ClientHScanNoValuesMethod{source: nil},
		cMSMerge:                     &ClientCMSMergeMethod{source: nil},
		xRevRange:                    &ClientXRevRangeMethod{source: nil},
		xAutoClaimJustID:             &ClientXAutoClaimJustIDMethod{source: nil},
		echo:                         &ClientEchoMethod{source: nil},
		newSynUpdateBuilder:          &ClientNewSynUpdateBuilderMethod{source: nil},
		xGroupCreate:                 &ClientXGroupCreateMethod{source: nil},
		poolStats:                    &ClientPoolStatsMethod{source: nil},
		eval:                         &ClientEvalMethod{source: nil},
		sPop:                         &ClientSPopMethod{source: nil},
		setArgs:                      &ClientSetArgsMethod{source: nil},
		xGroupDelConsumer:            &ClientXGroupDelConsumerMethod{source: nil},
		rPopLPush:                    &ClientRPopLPushMethod{source: nil},
		hMGet:                        &ClientHMGetMethod{source: nil},
		flushAll:                     &ClientFlushAllMethod{source: nil},
		clusterNodes:                 &ClientClusterNodesMethod{source: nil},
		topKQuery:                    &ClientTopKQueryMethod{source: nil},
		cMSQuery:                     &ClientCMSQueryMethod{source: nil},
		scriptExists:                 &ClientScriptExistsMethod{source: nil},
		pFMerge:                      &ClientPFMergeMethod{source: nil},
		newDropIndexBuilder:          &ClientNewDropIndexBuilderMethod{source: nil},
		txPipelined:                  &ClientTxPipelinedMethod{source: nil},
		newSearchInfoBuilder:         &ClientNewSearchInfoBuilderMethod{source: nil},
		zPopMax:                      &ClientZPopMaxMethod{source: nil},
		functionKill:                 &ClientFunctionKillMethod{source: nil},
		pipelined:                    &ClientPipelinedMethod{source: nil},
		xDelEx:                       &ClientXDelExMethod{source: nil},
		save:                         &ClientSaveMethod{source: nil},
		xPending:                     &ClientXPendingMethod{source: nil},
		tSMRange:                     &ClientTSMRangeMethod{source: nil},
		sRandMember:                  &ClientSRandMemberMethod{source: nil},
		lInsert:                      &ClientLInsertMethod{source: nil},
		evalSha:                      &ClientEvalShaMethod{source: nil},
		fTSearchWithArgs:             &ClientFTSearchWithArgsMethod{source: nil},
		cFLoadChunk:                  &ClientCFLoadChunkMethod{source: nil},
		geoSearchStore:               &ClientGeoSearchStoreMethod{source: nil},
		zRevRankWithScore:            &ClientZRevRankWithScoreMethod{source: nil},
		tSMAdd:                       &ClientTSMAddMethod{source: nil},
		cFReserveMaxIterations:       &ClientCFReserveMaxIterationsMethod{source: nil},
		strLen:                       &ClientStrLenMethod{source: nil},
		bLMPop:                       &ClientBLMPopMethod{source: nil},
		hExpireTime:                  &ClientHExpireTimeMethod{source: nil},
		xInfoStreamFull:              &ClientXInfoStreamFullMethod{source: nil},
		tSQueryIndex:                 &ClientTSQueryIndexMethod{source: nil},
		xInfoStream:                  &ClientXInfoStreamMethod{source: nil},
		tSRange:                      &ClientTSRangeMethod{source: nil},
		vRandMemberCount:             &ClientVRandMemberCountMethod{source: nil},
		publish:                      &ClientPublishMethod{source: nil},
		zScan:                        &ClientZScanMethod{source: nil},
		tSDeleteRule:                 &ClientTSDeleteRuleMethod{source: nil},
		cFReserveBucketSize:          &ClientCFReserveBucketSizeMethod{source: nil},
		sortInterfaces:               &ClientSortInterfacesMethod{source: nil},
		vLinks:                       &ClientVLinksMethod{source: nil},
		hGetAll:                      &ClientHGetAllMethod{source: nil},
		functionLoadReplace:          &ClientFunctionLoadReplaceMethod{source: nil},
		clusterCountFailureReports:   &ClientClusterCountFailureReportsMethod{source: nil},
		tSRevRange:                   &ClientTSRevRangeMethod{source: nil},
		jSONType:                     &ClientJSONTypeMethod{source: nil},
		clientID:                     &ClientClientIDMethod{source: nil},
		lLen:                         &ClientLLenMethod{source: nil},
		hGetEX:                       &ClientHGetEXMethod{source: nil},
		bRPopLPush:                   &ClientBRPopLPushMethod{source: nil},
		expire:                       &ClientExpireMethod{source: nil},
		clientKill:                   &ClientClientKillMethod{source: nil},
		bFExists:                     &ClientBFExistsMethod{source: nil},
		jSONObjLen:                   &ClientJSONObjLenMethod{source: nil},
		tSMRevRange:                  &ClientTSMRevRangeMethod{source: nil},
		mGet:                         &ClientMGetMethod{source: nil},
		tDigestByRevRank:             &ClientTDigestByRevRankMethod{source: nil},
		lPos:                         &ClientLPosMethod{source: nil},
		sUnion:                       &ClientSUnionMethod{source: nil},
		jSONClear:                    &ClientJSONClearMethod{source: nil},
		del:                          &ClientDelMethod{source: nil},
		tSCreate:                     &ClientTSCreateMethod{source: nil},
		tDigestCDF:                   &ClientTDigestCDFMethod{source: nil},
		sortRO:                       &ClientSortROMethod{source: nil},
		xReadStreams:                 &ClientXReadStreamsMethod{source: nil},
		bitOpOr:                      &ClientBitOpOrMethod{source: nil},
		setNX:                        &ClientSetNXMethod{source: nil},
		zRangeByScoreWithScores:      &ClientZRangeByScoreWithScoresMethod{source: nil},
		xGroupDestroy:                &ClientXGroupDestroyMethod{source: nil},
		jSONArrIndex:                 &ClientJSONArrIndexMethod{source: nil},
		jSONMerge:                    &ClientJSONMergeMethod{source: nil},
		clientUnpause:                &ClientClientUnpauseMethod{source: nil},
		zRankWithScore:               &ClientZRankWithScoreMethod{source: nil},
		geoHash:                      &ClientGeoHashMethod{source: nil},
		flushDBAsync:                 &ClientFlushDBAsyncMethod{source: nil},
		bitOpDiff1:                   &ClientBitOpDiff1Method{source: nil},
		jSONArrTrim:                  &ClientJSONArrTrimMethod{source: nil},
		hPExpireAt:                   &ClientHPExpireAtMethod{source: nil},
		lastSave:                     &ClientLastSaveMethod{source: nil},
		restore:                      &ClientRestoreMethod{source: nil},
		fTAlter:                      &ClientFTAlterMethod{source: nil},
		close:                        &ClientCloseMethod{source: nil},
		hExpireWithArgs:              &ClientHExpireWithArgsMethod{source: nil},
		do:                           &ClientDoMethod{source: nil},
		xAdd:                         &ClientXAddMethod{source: nil},
		objectIdleTime:               &ClientObjectIdleTimeMethod{source: nil},
		pubSubNumPat:                 &ClientPubSubNumPatMethod{source: nil},
		hDel:                         &ClientHDelMethod{source: nil},
		hIncrBy:                      &ClientHIncrByMethod{source: nil},
		rPush:                        &ClientRPushMethod{source: nil},
		zRevRangeByScoreWithScores:   &ClientZRevRangeByScoreWithScoresMethod{source: nil},
		tDigestMax:                   &ClientTDigestMaxMethod{source: nil},
		pExpire:                      &ClientPExpireMethod{source: nil},
		cFScanDump:                   &ClientCFScanDumpMethod{source: nil},
		clusterResetSoft:             &ClientClusterResetSoftMethod{source: nil},
		expireLT:                     &ClientExpireLTMethod{source: nil},
		readOnly:                     &ClientReadOnlyMethod{source: nil},
		lCS:                          &ClientLCSMethod{source: nil},
		fTExplain:                    &ClientFTExplainMethod{source: nil},
		bFReserveNonScaling:          &ClientBFReserveNonScalingMethod{source: nil},
		zInter:                       &ClientZInterMethod{source: nil},
		zCard:                        &ClientZCardMethod{source: nil},
		tDigestQuantile:              &ClientTDigestQuantileMethod{source: nil},
		quit:                         &ClientQuitMethod{source: nil},
		shutdownSave:                 &ClientShutdownSaveMethod{source: nil},
		aCLLogReset:                  &ClientACLLogResetMethod{source: nil},
		topKAdd:                      &ClientTopKAddMethod{source: nil},
		fTInfo:                       &ClientFTInfoMethod{source: nil},
		hSetEX:                       &ClientHSetEXMethod{source: nil},
		get:                          &ClientGetMethod{source: nil},
		topKCount:                    &ClientTopKCountMethod{source: nil},
		xTrimMinIDMode:               &ClientXTrimMinIDModeMethod{source: nil},
		bitField:                     &ClientBitFieldMethod{source: nil},
		sPublish:                     &ClientSPublishMethod{source: nil},
		geoRadiusStore:               &ClientGeoRadiusStoreMethod{source: nil},
		cFReserveExpansion:           &ClientCFReserveExpansionMethod{source: nil},
		evalShaRO:                    &ClientEvalShaROMethod{source: nil},
		jSONStrLen:                   &ClientJSONStrLenMethod{source: nil},
		bLMove:                       &ClientBLMoveMethod{source: nil},
		memoryUsage:                  &ClientMemoryUsageMethod{source: nil},
		zPopMin:                      &ClientZPopMinMethod{source: nil},
		hGetDel:                      &ClientHGetDelMethod{source: nil},
		bitFieldRO:                   &ClientBitFieldROMethod{source: nil},
		info:                         &ClientInfoMethod{source: nil},
		sCard:                        &ClientSCardMethod{source: nil},
		cMSIncrBy:                    &ClientCMSIncrByMethod{source: nil},
		fTAggregateWithArgs:          &ClientFTAggregateWithArgsMethod{source: nil},
		clusterCountKeysInSlot:       &ClientClusterCountKeysInSlotMethod{source: nil},
		jSONForget:                   &ClientJSONForgetMethod{source: nil},
		sAdd:                         &ClientSAddMethod{source: nil},
		clusterDelSlotsRange:         &ClientClusterDelSlotsRangeMethod{source: nil},
		zRangeStore:                  &ClientZRangeStoreMethod{source: nil},
		zDiff:                        &ClientZDiffMethod{source: nil},
		clusterFailover:              &ClientClusterFailoverMethod{source: nil},
		pubSubChannels:               &ClientPubSubChannelsMethod{source: nil},
		lTrim:                        &ClientLTrimMethod{source: nil},
		jSONMGet:                     &ClientJSONMGetMethod{source: nil},
		lMPop:                        &ClientLMPopMethod{source: nil},
		zRevRangeByLex:               &ClientZRevRangeByLexMethod{source: nil},
		sIsMember:                    &ClientSIsMemberMethod{source: nil},
		tSCreateRule:                 &ClientTSCreateRuleMethod{source: nil},
		configSet:                    &ClientConfigSetMethod{source: nil},
		bFLoadChunk:                  &ClientBFLoadChunkMethod{source: nil},
		zAddXX:                       &ClientZAddXXMethod{source: nil},
		bFReserveWithArgs:            &ClientBFReserveWithArgsMethod{source: nil},
		bZMPop:                       &ClientBZMPopMethod{source: nil},
		xAutoClaim:                   &ClientXAutoClaimMethod{source: nil},
		newCursorBuilder:             &ClientNewCursorBuilderMethod{source: nil},
		functionDelete:               &ClientFunctionDeleteMethod{source: nil},
		clientUnblockWithError:       &ClientClientUnblockWithErrorMethod{source: nil},
		jSONNumIncrBy:                &ClientJSONNumIncrByMethod{source: nil},
		bitOpAnd:                     &ClientBitOpAndMethod{source: nil},
		sMembersMap:                  &ClientSMembersMapMethod{source: nil},
		zRevRangeByScore:             &ClientZRevRangeByScoreMethod{source: nil},
		getRange:                     &ClientGetRangeMethod{source: nil},
		xReadGroup:                   &ClientXReadGroupMethod{source: nil},
		clusterSlaves:                &ClientClusterSlavesMethod{source: nil},
		sRandMemberN:                 &ClientSRandMemberNMethod{source: nil},
		tDigestMin:                   &ClientTDigestMinMethod{source: nil},
		zInterCard:                   &ClientZInterCardMethod{source: nil},
		newDictBuilder:               &ClientNewDictBuilderMethod{source: nil},
		zRank:                        &ClientZRankMethod{source: nil},
		fTCreate:                     &ClientFTCreateMethod{source: nil},
		txPipeline:                   &ClientTxPipelineMethod{source: nil},
		zRangeByScore:                &ClientZRangeByScoreMethod{source: nil},
		clusterMyID:                  &ClientClusterMyIDMethod{source: nil},
		tSDecrBy:                     &ClientTSDecrByMethod{source: nil},
		bitOpDiff:                    &ClientBitOpDiffMethod{source: nil},
		fTDropIndexWithArgs:          &ClientFTDropIndexWithArgsMethod{source: nil},
		bFInfoSize:                   &ClientBFInfoSizeMethod{source: nil},
		aCLDryRun:                    &ClientACLDryRunMethod{source: nil},
		withTimeout:                  &ClientWithTimeoutMethod{source: nil},
		bFAdd:                        &ClientBFAddMethod{source: nil},
		fTSpellCheckWithArgs:         &ClientFTSpellCheckWithArgsMethod{source: nil},
		newSpellCheckBuilder:         &ClientNewSpellCheckBuilderMethod{source: nil},
		cFReserve:                    &ClientCFReserveMethod{source: nil},
		rPushX:                       &ClientRPushXMethod{source: nil},
		vSetAttr:                     &ClientVSetAttrMethod{source: nil},
		sInterCard:                   &ClientSInterCardMethod{source: nil},
		lMove:                        &ClientLMoveMethod{source: nil},
		mSet:                         &ClientMSetMethod{source: nil},
		tDigestRank:                  &ClientTDigestRankMethod{source: nil},
		cFAdd:                        &ClientCFAddMethod{source: nil},
		xRangeN:                      &ClientXRangeNMethod{source: nil},
		sync:                         &ClientSyncMethod{source: nil},
		objectFreq:                   &ClientObjectFreqMethod{source: nil},
		configResetStat:              &ClientConfigResetStatMethod{source: nil},
		bitOpNot:                     &ClientBitOpNotMethod{source: nil},
		pubSubNumSub:                 &ClientPubSubNumSubMethod{source: nil},
		string:                       &ClientStringMethod{source: nil},
		bFInfoFilters:                &ClientBFInfoFiltersMethod{source: nil},
		xTrimMaxLenMode:              &ClientXTrimMaxLenModeMethod{source: nil},
		sortStore:                    &ClientSortStoreMethod{source: nil},
		tSDecrByWithArgs:             &ClientTSDecrByWithArgsMethod{source: nil},
		tTL:                          &ClientTTLMethod{source: nil},
		jSONArrTrimWithArgs:          &ClientJSONArrTrimWithArgsMethod{source: nil},
		fTSynUpdateWithArgs:          &ClientFTSynUpdateWithArgsMethod{source: nil},
		hKeys:                        &ClientHKeysMethod{source: nil},
		zRemRangeByLex:               &ClientZRemRangeByLexMethod{source: nil},
		pExpireAt:                    &ClientPExpireAtMethod{source: nil},
		lPopCount:                    &ClientLPopCountMethod{source: nil},
		zCount:                       &ClientZCountMethod{source: nil},
		vSim:                         &ClientVSimMethod{source: nil},
		decrBy:                       &ClientDecrByMethod{source: nil},
		scan:                         &ClientScanMethod{source: nil},
		hPersist:                     &ClientHPersistMethod{source: nil},
		newCreateIndexBuilder:        &ClientNewCreateIndexBuilderMethod{source: nil},
		hPExpireAtWithArgs:           &ClientHPExpireAtWithArgsMethod{source: nil},
		jSONArrIndexWithArgs:         &ClientJSONArrIndexWithArgsMethod{source: nil},
		zIncrBy:                      &ClientZIncrByMethod{source: nil},
		configGet:                    &ClientConfigGetMethod{source: nil},
		sInterStore:                  &ClientSInterStoreMethod{source: nil},
		jSONDel:                      &ClientJSONDelMethod{source: nil},
		fTExplainCli:                 &ClientFTExplainCliMethod{source: nil},
		bFMAdd:                       &ClientBFMAddMethod{source: nil},
		getSet:                       &ClientGetSetMethod{source: nil},
		pubSubShardNumSub:            &ClientPubSubShardNumSubMethod{source: nil},
		debugObject:                  &ClientDebugObjectMethod{source: nil},
		jSONArrInsert:                &ClientJSONArrInsertMethod{source: nil},
		jSONSetMode:                  &ClientJSONSetModeMethod{source: nil},
		aCLList:                      &ClientACLListMethod{source: nil},
		aCLCatArgs:                   &ClientACLCatArgsMethod{source: nil},
		clusterDelSlots:              &ClientClusterDelSlotsMethod{source: nil},
		xTrimMaxLenApproxMode:        &ClientXTrimMaxLenApproxModeMethod{source: nil},
		zRangeArgsWithScores:         &ClientZRangeArgsWithScoresMethod{source: nil},
		xTrimMaxLen:                  &ClientXTrimMaxLenMethod{source: nil},
		bitPosSpan:                   &ClientBitPosSpanMethod{source: nil},
		xInfoGroups:                  &ClientXInfoGroupsMethod{source: nil},
		exists:                       &ClientExistsMethod{source: nil},
		move:                         &ClientMoveMethod{source: nil},
		vRandMember:                  &ClientVRandMemberMethod{source: nil},
		conn:                         &ClientConnMethod{source: nil},
		xRead:                        &ClientXReadMethod{source: nil},
	}
}

func NewClientClassFrom(source *v9src.Client) data.ClassStmt {
	return &ClientClass{
		source:                       source,
		pTTL:                         &ClientPTTLMethod{source: source},
		wait:                         &ClientWaitMethod{source: source},
		mSetNX:                       &ClientMSetNXMethod{source: source},
		bitField:                     &ClientBitFieldMethod{source: source},
		pubSubShardChannels:          &ClientPubSubShardChannelsMethod{source: source},
		sMembers:                     &ClientSMembersMethod{source: source},
		functionFlushAsync:           &ClientFunctionFlushAsyncMethod{source: source},
		clusterCountFailureReports:   &ClientClusterCountFailureReportsMethod{source: source},
		zInterStore:                  &ClientZInterStoreMethod{source: source},
		bFInfoItems:                  &ClientBFInfoItemsMethod{source: source},
		fTSpellCheck:                 &ClientFTSpellCheckMethod{source: source},
		getDel:                       &ClientGetDelMethod{source: source},
		xRead:                        &ClientXReadMethod{source: source},
		bRPop:                        &ClientBRPopMethod{source: source},
		geoSearchLocation:            &ClientGeoSearchLocationMethod{source: source},
		hStrLen:                      &ClientHStrLenMethod{source: source},
		tDigestCreateWithCompression: &ClientTDigestCreateWithCompressionMethod{source: source},
		xClaim:                       &ClientXClaimMethod{source: source},
		sAdd:                         &ClientSAddMethod{source: source},
		exists:                       &ClientExistsMethod{source: source},
		fTDictAdd:                    &ClientFTDictAddMethod{source: source},
		cFAdd:                        &ClientCFAddMethod{source: source},
		xDel:                         &ClientXDelMethod{source: source},
		keys:                         &ClientKeysMethod{source: source},
		vSim:                         &ClientVSimMethod{source: source},
		tDigestByRevRank:             &ClientTDigestByRevRankMethod{source: source},
		cMSQuery:                     &ClientCMSQueryMethod{source: source},
		tSMGet:                       &ClientTSMGetMethod{source: source},
		decrBy:                       &ClientDecrByMethod{source: source},
		objectIdleTime:               &ClientObjectIdleTimeMethod{source: source},
		lPosCount:                    &ClientLPosCountMethod{source: source},
		hScanNoValues:                &ClientHScanNoValuesMethod{source: source},
		bFInfoSize:                   &ClientBFInfoSizeMethod{source: source},
		clusterInfo:                  &ClientClusterInfoMethod{source: source},
		tSMGetWithArgs:               &ClientTSMGetWithArgsMethod{source: source},
		shutdown:                     &ClientShutdownMethod{source: source},
		tSGetWithArgs:                &ClientTSGetWithArgsMethod{source: source},
		clientPause:                  &ClientClientPauseMethod{source: source},
		lMPop:                        &ClientLMPopMethod{source: source},
		cFCount:                      &ClientCFCountMethod{source: source},
		hSetEXWithArgs:               &ClientHSetEXWithArgsMethod{source: source},
		pFMerge:                      &ClientPFMergeMethod{source: source},
		jSONSet:                      &ClientJSONSetMethod{source: source},
		xReadStreams:                 &ClientXReadStreamsMethod{source: source},
		functionList:                 &ClientFunctionListMethod{source: source},
		zRank:                        &ClientZRankMethod{source: source},
		lMove:                        &ClientLMoveMethod{source: source},
		bFInsert:                     &ClientBFInsertMethod{source: source},
		jSONArrIndex:                 &ClientJSONArrIndexMethod{source: source},
		zRankWithScore:               &ClientZRankWithScoreMethod{source: source},
		xGroupCreateConsumer:         &ClientXGroupCreateConsumerMethod{source: source},
		expireTime:                   &ClientExpireTimeMethod{source: source},
		tSMRange:                     &ClientTSMRangeMethod{source: source},
		zUnionWithScores:             &ClientZUnionWithScoresMethod{source: source},
		zAddNX:                       &ClientZAddNXMethod{source: source},
		mGet:                         &ClientMGetMethod{source: source},
		zLexCount:                    &ClientZLexCountMethod{source: source},
		cFInsert:                     &ClientCFInsertMethod{source: source},
		bFScanDump:                   &ClientBFScanDumpMethod{source: source},
		bZPopMin:                     &ClientBZPopMinMethod{source: source},
		zCount:                       &ClientZCountMethod{source: source},
		tSCreateRule:                 &ClientTSCreateRuleMethod{source: source},
		lSet:                         &ClientLSetMethod{source: source},
		xTrimMinIDApprox:             &ClientXTrimMinIDApproxMethod{source: source},
		geoSearch:                    &ClientGeoSearchMethod{source: source},
		vLinksWithScores:             &ClientVLinksWithScoresMethod{source: source},
		infoMap:                      &ClientInfoMapMethod{source: source},
		cMSMergeWithWeight:           &ClientCMSMergeWithWeightMethod{source: source},
		configRewrite:                &ClientConfigRewriteMethod{source: source},
		fTAlter:                      &ClientFTAlterMethod{source: source},
		sRandMemberN:                 &ClientSRandMemberNMethod{source: source},
		hGetEX:                       &ClientHGetEXMethod{source: source},
		zPopMax:                      &ClientZPopMaxMethod{source: source},
		vClearAttributes:             &ClientVClearAttributesMethod{source: source},
		incrByFloat:                  &ClientIncrByFloatMethod{source: source},
		clientKillByFilter:           &ClientClientKillByFilterMethod{source: source},
		xInfoConsumers:               &ClientXInfoConsumersMethod{source: source},
		topKListWithCount:            &ClientTopKListWithCountMethod{source: source},
		evalShaRO:                    &ClientEvalShaROMethod{source: source},
		bFLoadChunk:                  &ClientBFLoadChunkMethod{source: source},
		info:                         &ClientInfoMethod{source: source},
		touch:                        &ClientTouchMethod{source: source},
		topKCount:                    &ClientTopKCountMethod{source: source},
		cMSInfo:                      &ClientCMSInfoMethod{source: source},
		vRandMember:                  &ClientVRandMemberMethod{source: source},
		functionStats:                &ClientFunctionStatsMethod{source: source},
		xInfoGroups:                  &ClientXInfoGroupsMethod{source: source},
		jSONMGet:                     &ClientJSONMGetMethod{source: source},
		fTSynUpdateWithArgs:          &ClientFTSynUpdateWithArgsMethod{source: source},
		sortRO:                       &ClientSortROMethod{source: source},
		shutdownSave:                 &ClientShutdownSaveMethod{source: source},
		jSONArrPop:                   &ClientJSONArrPopMethod{source: source},
		lPos:                         &ClientLPosMethod{source: source},
		flushDB:                      &ClientFlushDBMethod{source: source},
		zInter:                       &ClientZInterMethod{source: source},
		fTConfigSet:                  &ClientFTConfigSetMethod{source: source},
		tTL:                          &ClientTTLMethod{source: source},
		fTDropIndex:                  &ClientFTDropIndexMethod{source: source},
		fTAggregate:                  &ClientFTAggregateMethod{source: source},
		time:                         &ClientTimeMethod{source: source},
		clusterResetSoft:             &ClientClusterResetSoftMethod{source: source},
		getSet:                       &ClientGetSetMethod{source: source},
		bLPop:                        &ClientBLPopMethod{source: source},
		fTAggregateWithArgs:          &ClientFTAggregateWithArgsMethod{source: source},
		tDigestAdd:                   &ClientTDigestAddMethod{source: source},
		vGetAttr:                     &ClientVGetAttrMethod{source: source},
		lInsertBefore:                &ClientLInsertBeforeMethod{source: source},
		copy:                         &ClientCopyMethod{source: source},
		newSearchBuilder:             &ClientNewSearchBuilderMethod{source: source},
		bFReserveExpansion:           &ClientBFReserveExpansionMethod{source: source},
		newTagValsBuilder:            &ClientNewTagValsBuilderMethod{source: source},
		txPipeline:                   &ClientTxPipelineMethod{source: source},
		xGroupCreateMkStream:         &ClientXGroupCreateMkStreamMethod{source: source},
		sIsMember:                    &ClientSIsMemberMethod{source: source},
		hVals:                        &ClientHValsMethod{source: source},
		cFLoadChunk:                  &ClientCFLoadChunkMethod{source: source},
		vSimWithScores:               &ClientVSimWithScoresMethod{source: source},
		bitOpAndOr:                   &ClientBitOpAndOrMethod{source: source},
		objectEncoding:               &ClientObjectEncodingMethod{source: source},
		xInfoStreamFull:              &ClientXInfoStreamFullMethod{source: source},
		hExists:                      &ClientHExistsMethod{source: source},
		rPush:                        &ClientRPushMethod{source: source},
		hPExpireTime:                 &ClientHPExpireTimeMethod{source: source},
		clusterNodes:                 &ClientClusterNodesMethod{source: source},
		getBit:                       &ClientGetBitMethod{source: source},
		cFReserveMaxIterations:       &ClientCFReserveMaxIterationsMethod{source: source},
		readWrite:                    &ClientReadWriteMethod{source: source},
		quit:                         &ClientQuitMethod{source: source},
		memoryUsage:                  &ClientMemoryUsageMethod{source: source},
		strLen:                       &ClientStrLenMethod{source: source},
		zRangeStore:                  &ClientZRangeStoreMethod{source: source},
		pExpire:                      &ClientPExpireMethod{source: source},
		jSONMSetArgs:                 &ClientJSONMSetArgsMethod{source: source},
		xTrimMinIDApproxMode:         &ClientXTrimMinIDApproxModeMethod{source: source},
		tSRangeWithArgs:              &ClientTSRangeWithArgsMethod{source: source},
		fT_List:                      &ClientFT_ListMethod{source: source},
		newCreateIndexBuilder:        &ClientNewCreateIndexBuilderMethod{source: source},
		tSRange:                      &ClientTSRangeMethod{source: source},
		tDigestMax:                   &ClientTDigestMaxMethod{source: source},
		jSONArrLen:                   &ClientJSONArrLenMethod{source: source},
		bitOpOr:                      &ClientBitOpOrMethod{source: source},
		objectFreq:                   &ClientObjectFreqMethod{source: source},
		fTSearchWithArgs:             &ClientFTSearchWithArgsMethod{source: source},
		bZMPop:                       &ClientBZMPopMethod{source: source},
		hTTL:                         &ClientHTTLMethod{source: source},
		ping:                         &ClientPingMethod{source: source},
		hGet:                         &ClientHGetMethod{source: source},
		scriptLoad:                   &ClientScriptLoadMethod{source: source},
		geoDist:                      &ClientGeoDistMethod{source: source},
		jSONGetWithArgs:              &ClientJSONGetWithArgsMethod{source: source},
		jSONDebugMemory:              &ClientJSONDebugMemoryMethod{source: source},
		clusterGetKeysInSlot:         &ClientClusterGetKeysInSlotMethod{source: source},
		scanType:                     &ClientScanTypeMethod{source: source},
		publish:                      &ClientPublishMethod{source: source},
		xReadGroup:                   &ClientXReadGroupMethod{source: source},
		zDiffStore:                   &ClientZDiffStoreMethod{source: source},
		tSMRevRange:                  &ClientTSMRevRangeMethod{source: source},
		get:                          &ClientGetMethod{source: source},
		sSubscribe:                   &ClientSSubscribeMethod{source: source},
		bFCard:                       &ClientBFCardMethod{source: source},
		bitOpXor:                     &ClientBitOpXorMethod{source: source},
		bgSave:                       &ClientBgSaveMethod{source: source},
		sInterCard:                   &ClientSInterCardMethod{source: source},
		jSONToggle:                   &ClientJSONToggleMethod{source: source},
		sUnionStore:                  &ClientSUnionStoreMethod{source: source},
		evalSha:                      &ClientEvalShaMethod{source: source},
		addHook:                      &ClientAddHookMethod{source: source},
		fTExplain:                    &ClientFTExplainMethod{source: source},
		cMSIncrBy:                    &ClientCMSIncrByMethod{source: source},
		hRandField:                   &ClientHRandFieldMethod{source: source},
		echo:                         &ClientEchoMethod{source: source},
		vRandMemberCount:             &ClientVRandMemberCountMethod{source: source},
		monitor:                      &ClientMonitorMethod{source: source},
		bitOpDiff:                    &ClientBitOpDiffMethod{source: source},
		fTConfigGet:                  &ClientFTConfigGetMethod{source: source},
		sCard:                        &ClientSCardMethod{source: source},
		fCall:                        &ClientFCallMethod{source: source},
		tSInfoWithArgs:               &ClientTSInfoWithArgsMethod{source: source},
		hExpireWithArgs:              &ClientHExpireWithArgsMethod{source: source},
		restoreReplace:               &ClientRestoreReplaceMethod{source: source},
		jSONArrTrim:                  &ClientJSONArrTrimMethod{source: source},
		slowLogGet:                   &ClientSlowLogGetMethod{source: source},
		decr:                         &ClientDecrMethod{source: source},
		setNX:                        &ClientSetNXMethod{source: source},
		clusterShards:                &ClientClusterShardsMethod{source: source},
		lRem:                         &ClientLRemMethod{source: source},
		tDigestRank:                  &ClientTDigestRankMethod{source: source},
		xRevRange:                    &ClientXRevRangeMethod{source: source},
		xClaimJustID:                 &ClientXClaimJustIDMethod{source: source},
		xAutoClaimJustID:             &ClientXAutoClaimJustIDMethod{source: source},
		bitOpAnd:                     &ClientBitOpAndMethod{source: source},
		hLen:                         &ClientHLenMethod{source: source},
		do:                           &ClientDoMethod{source: source},
		cFReserveExpansion:           &ClientCFReserveExpansionMethod{source: source},
		xRevRangeN:                   &ClientXRevRangeNMethod{source: source},
		bitFieldRO:                   &ClientBitFieldROMethod{source: source},
		cMSInitByProb:                &ClientCMSInitByProbMethod{source: source},
		persist:                      &ClientPersistMethod{source: source},
		clusterSlots:                 &ClientClusterSlotsMethod{source: source},
		configGet:                    &ClientConfigGetMethod{source: source},
		zRandMember:                  &ClientZRandMemberMethod{source: source},
		topKList:                     &ClientTopKListMethod{source: source},
		aCLList:                      &ClientACLListMethod{source: source},
		xTrimMaxLenMode:              &ClientXTrimMaxLenModeMethod{source: source},
		mSet:                         &ClientMSetMethod{source: source},
		clientGetName:                &ClientClientGetNameMethod{source: source},
		migrate:                      &ClientMigrateMethod{source: source},
		clientList:                   &ClientClientListMethod{source: source},
		tSRevRange:                   &ClientTSRevRangeMethod{source: source},
		incrBy:                       &ClientIncrByMethod{source: source},
		bLMove:                       &ClientBLMoveMethod{source: source},
		lPopCount:                    &ClientLPopCountMethod{source: source},
		lIndex:                       &ClientLIndexMethod{source: source},
		clusterAddSlots:              &ClientClusterAddSlotsMethod{source: source},
		bFInfoArg:                    &ClientBFInfoArgMethod{source: source},
		xTrimMaxLenApprox:            &ClientXTrimMaxLenApproxMethod{source: source},
		bFMAdd:                       &ClientBFMAddMethod{source: source},
		vDim:                         &ClientVDimMethod{source: source},
		functionDelete:               &ClientFunctionDeleteMethod{source: source},
		setBit:                       &ClientSetBitMethod{source: source},
		zMScore:                      &ClientZMScoreMethod{source: source},
		fTDictDump:                   &ClientFTDictDumpMethod{source: source},
		tSAlter:                      &ClientTSAlterMethod{source: source},
		xRange:                       &ClientXRangeMethod{source: source},
		zUnionStore:                  &ClientZUnionStoreMethod{source: source},
		newDictBuilder:               &ClientNewDictBuilderMethod{source: source},
		bLMPop:                       &ClientBLMPopMethod{source: source},
		topKInfo:                     &ClientTopKInfoMethod{source: source},
		fTCursorRead:                 &ClientFTCursorReadMethod{source: source},
		tSAdd:                        &ClientTSAddMethod{source: source},
		zRangeWithScores:             &ClientZRangeWithScoresMethod{source: source},
		expireAt:                     &ClientExpireAtMethod{source: source},
		tDigestMerge:                 &ClientTDigestMergeMethod{source: source},
		xTrimMaxLen:                  &ClientXTrimMaxLenMethod{source: source},
		flushAllAsync:                &ClientFlushAllAsyncMethod{source: source},
		zRangeByLex:                  &ClientZRangeByLexMethod{source: source},
		pubSubNumPat:                 &ClientPubSubNumPatMethod{source: source},
		xGroupCreate:                 &ClientXGroupCreateMethod{source: source},
		bitOpOne:                     &ClientBitOpOneMethod{source: source},
		expireGT:                     &ClientExpireGTMethod{source: source},
		jSONMSet:                     &ClientJSONMSetMethod{source: source},
		cFReserveBucketSize:          &ClientCFReserveBucketSizeMethod{source: source},
		vLinks:                       &ClientVLinksMethod{source: source},
		restore:                      &ClientRestoreMethod{source: source},
		tSGet:                        &ClientTSGetMethod{source: source},
		hSet:                         &ClientHSetMethod{source: source},
		sInterStore:                  &ClientSInterStoreMethod{source: source},
		tSDeleteRule:                 &ClientTSDeleteRuleMethod{source: source},
		tSIncrByWithArgs:             &ClientTSIncrByWithArgsMethod{source: source},
		geoRadiusStore:               &ClientGeoRadiusStoreMethod{source: source},
		expire:                       &ClientExpireMethod{source: source},
		xGroupDestroy:                &ClientXGroupDestroyMethod{source: source},
		sMIsMember:                   &ClientSMIsMemberMethod{source: source},
		clientUnblockWithError:       &ClientClientUnblockWithErrorMethod{source: source},
		debugObject:                  &ClientDebugObjectMethod{source: source},
		zRem:                         &ClientZRemMethod{source: source},
		aCLCatArgs:                   &ClientACLCatArgsMethod{source: source},
		tSCreateRuleWithArgs:         &ClientTSCreateRuleWithArgsMethod{source: source},
		scriptKill:                   &ClientScriptKillMethod{source: source},
		pExpireAt:                    &ClientPExpireAtMethod{source: source},
		setEx:                        &ClientSetExMethod{source: source},
		clientUnblock:                &ClientClientUnblockMethod{source: source},
		newSearchInfoBuilder:         &ClientNewSearchInfoBuilderMethod{source: source},
		hGetDel:                      &ClientHGetDelMethod{source: source},
		rename:                       &ClientRenameMethod{source: source},
		bFInfoFilters:                &ClientBFInfoFiltersMethod{source: source},
		bFReserve:                    &ClientBFReserveMethod{source: source},
		subscribe:                    &ClientSubscribeMethod{source: source},
		tDigestCreate:                &ClientTDigestCreateMethod{source: source},
		geoRadius:                    &ClientGeoRadiusMethod{source: source},
		move:                         &ClientMoveMethod{source: source},
		jSONArrTrimWithArgs:          &ClientJSONArrTrimWithArgsMethod{source: source},
		sInter:                       &ClientSInterMethod{source: source},
		hSetEX:                       &ClientHSetEXMethod{source: source},
		jSONSetMode:                  &ClientJSONSetModeMethod{source: source},
		tSMRangeWithArgs:             &ClientTSMRangeWithArgsMethod{source: source},
		zUnion:                       &ClientZUnionMethod{source: source},
		configSet:                    &ClientConfigSetMethod{source: source},
		xDelEx:                       &ClientXDelExMethod{source: source},
		tSDecrByWithArgs:             &ClientTSDecrByWithArgsMethod{source: source},
		jSONDel:                      &ClientJSONDelMethod{source: source},
		fTAliasAdd:                   &ClientFTAliasAddMethod{source: source},
		bFReserveWithArgs:            &ClientBFReserveWithArgsMethod{source: source},
		zRandMemberWithScores:        &ClientZRandMemberWithScoresMethod{source: source},
		fTCreate:                     &ClientFTCreateMethod{source: source},
		hMSet:                        &ClientHMSetMethod{source: source},
		bFInfo:                       &ClientBFInfoMethod{source: source},
		hPTTL:                        &ClientHPTTLMethod{source: source},
		cMSInitByDim:                 &ClientCMSInitByDimMethod{source: source},
		xTrimMinIDMode:               &ClientXTrimMinIDModeMethod{source: source},
		topKQuery:                    &ClientTopKQueryMethod{source: source},
		bZPopMax:                     &ClientBZPopMaxMethod{source: source},
		bgRewriteAOF:                 &ClientBgRewriteAOFMethod{source: source},
		hGetAll:                      &ClientHGetAllMethod{source: source},
		fTSpellCheckWithArgs:         &ClientFTSpellCheckWithArgsMethod{source: source},
		sDiffStore:                   &ClientSDiffStoreMethod{source: source},
		sortInterfaces:               &ClientSortInterfacesMethod{source: source},
		pubSubNumSub:                 &ClientPubSubNumSubMethod{source: source},
		zRevRank:                     &ClientZRevRankMethod{source: source},
		tDigestReset:                 &ClientTDigestResetMethod{source: source},
		del:                          &ClientDelMethod{source: source},
		tSAddWithArgs:                &ClientTSAddWithArgsMethod{source: source},
		hKeys:                        &ClientHKeysMethod{source: source},
		lPush:                        &ClientLPushMethod{source: source},
		cFReserveWithArgs:            &ClientCFReserveWithArgsMethod{source: source},
		zScore:                       &ClientZScoreMethod{source: source},
		close:                        &ClientCloseMethod{source: source},
		sPopN:                        &ClientSPopNMethod{source: source},
		cFInsertNX:                   &ClientCFInsertNXMethod{source: source},
		aCLLog:                       &ClientACLLogMethod{source: source},
		geoPos:                       &ClientGeoPosMethod{source: source},
		jSONArrInsert:                &ClientJSONArrInsertMethod{source: source},
		jSONStrLen:                   &ClientJSONStrLenMethod{source: source},
		jSONObjLen:                   &ClientJSONObjLenMethod{source: source},
		jSONMerge:                    &ClientJSONMergeMethod{source: source},
		zAddGT:                       &ClientZAddGTMethod{source: source},
		hIncrBy:                      &ClientHIncrByMethod{source: source},
		clusterSlaves:                &ClientClusterSlavesMethod{source: source},
		zRevRankWithScore:            &ClientZRevRankWithScoreMethod{source: source},
		sync:                         &ClientSyncMethod{source: source},
		moduleLoadex:                 &ClientModuleLoadexMethod{source: source},
		geoRadiusByMemberStore:       &ClientGeoRadiusByMemberStoreMethod{source: source},
		bFReserveNonScaling:          &ClientBFReserveNonScalingMethod{source: source},
		cFReserve:                    &ClientCFReserveMethod{source: source},
		zDiffWithScores:              &ClientZDiffWithScoresMethod{source: source},
		tDigestRevRank:               &ClientTDigestRevRankMethod{source: source},
		bitOpNot:                     &ClientBitOpNotMethod{source: source},
		sPop:                         &ClientSPopMethod{source: source},
		zIncrBy:                      &ClientZIncrByMethod{source: source},
		newExplainBuilder:            &ClientNewExplainBuilderMethod{source: source},
		clientID:                     &ClientClientIDMethod{source: source},
		newAliasBuilder:              &ClientNewAliasBuilderMethod{source: source},
		vEmb:                         &ClientVEmbMethod{source: source},
		sMembersMap:                  &ClientSMembersMapMethod{source: source},
		clusterMyID:                  &ClientClusterMyIDMethod{source: source},
		tDigestCDF:                   &ClientTDigestCDFMethod{source: source},
		clusterKeySlot:               &ClientClusterKeySlotMethod{source: source},
		zRevRangeByScore:             &ClientZRevRangeByScoreMethod{source: source},
		expireLT:                     &ClientExpireLTMethod{source: source},
		vRem:                         &ClientVRemMethod{source: source},
		hDel:                         &ClientHDelMethod{source: source},
		tDigestInfo:                  &ClientTDigestInfoMethod{source: source},
		xAdd:                         &ClientXAddMethod{source: source},
		zCard:                        &ClientZCardMethod{source: source},
		fTAliasUpdate:                &ClientFTAliasUpdateMethod{source: source},
		aCLCat:                       &ClientACLCatMethod{source: source},
		clientInfo:                   &ClientClientInfoMethod{source: source},
		jSONObjKeys:                  &ClientJSONObjKeysMethod{source: source},
		cFExists:                     &ClientCFExistsMethod{source: source},
		txPipelined:                  &ClientTxPipelinedMethod{source: source},
		jSONStrAppend:                &ClientJSONStrAppendMethod{source: source},
		jSONType:                     &ClientJSONTypeMethod{source: source},
		functionRestore:              &ClientFunctionRestoreMethod{source: source},
		functionLoadReplace:          &ClientFunctionLoadReplaceMethod{source: source},
		vAdd:                         &ClientVAddMethod{source: source},
		hMGet:                        &ClientHMGetMethod{source: source},
		zMPop:                        &ClientZMPopMethod{source: source},
		command:                      &ClientCommandMethod{source: source},
		zAddArgsIncr:                 &ClientZAddArgsIncrMethod{source: source},
		scan:                         &ClientScanMethod{source: source},
		clusterResetHard:             &ClientClusterResetHardMethod{source: source},
		newSynUpdateBuilder:          &ClientNewSynUpdateBuilderMethod{source: source},
		eval:                         &ClientEvalMethod{source: source},
		tSRevRangeWithArgs:           &ClientTSRevRangeWithArgsMethod{source: source},
		hExpire:                      &ClientHExpireMethod{source: source},
		zRange:                       &ClientZRangeMethod{source: source},
		cFMExists:                    &ClientCFMExistsMethod{source: source},
		zRevRangeByLex:               &ClientZRevRangeByLexMethod{source: source},
		geoRadiusByMember:            &ClientGeoRadiusByMemberMethod{source: source},
		process:                      &ClientProcessMethod{source: source},
		zAdd:                         &ClientZAddMethod{source: source},
		fTExplainWithArgs:            &ClientFTExplainWithArgsMethod{source: source},
		bitCount:                     &ClientBitCountMethod{source: source},
		options:                      &ClientOptionsMethod{source: source},
		jSONArrAppend:                &ClientJSONArrAppendMethod{source: source},
		tSQueryIndex:                 &ClientTSQueryIndexMethod{source: source},
		pubSubChannels:               &ClientPubSubChannelsMethod{source: source},
		xLen:                         &ClientXLenMethod{source: source},
		lLen:                         &ClientLLenMethod{source: source},
		pFAdd:                        &ClientPFAddMethod{source: source},
		withTimeout:                  &ClientWithTimeoutMethod{source: source},
		setXX:                        &ClientSetXXMethod{source: source},
		clusterFailover:              &ClientClusterFailoverMethod{source: source},
		cMSMerge:                     &ClientCMSMergeMethod{source: source},
		zRangeByScoreWithScores:      &ClientZRangeByScoreWithScoresMethod{source: source},
		hExpireTime:                  &ClientHExpireTimeMethod{source: source},
		bFAdd:                        &ClientBFAddMethod{source: source},
		clusterDelSlots:              &ClientClusterDelSlotsMethod{source: source},
		clusterReplicate:             &ClientClusterReplicateMethod{source: source},
		tSIncrBy:                     &ClientTSIncrByMethod{source: source},
		append:                       &ClientAppendMethod{source: source},
		rPopCount:                    &ClientRPopCountMethod{source: source},
		clusterLinks:                 &ClientClusterLinksMethod{source: source},
		commandList:                  &ClientCommandListMethod{source: source},
		clientUnpause:                &ClientClientUnpauseMethod{source: source},
		cFDel:                        &ClientCFDelMethod{source: source},
		fTTagVals:                    &ClientFTTagValsMethod{source: source},
		bRPopLPush:                   &ClientBRPopLPushMethod{source: source},
		vCard:                        &ClientVCardMethod{source: source},
		bitOpDiff1:                   &ClientBitOpDiff1Method{source: source},
		sMove:                        &ClientSMoveMethod{source: source},
		zRemRangeByLex:               &ClientZRemRangeByLexMethod{source: source},
		geoHash:                      &ClientGeoHashMethod{source: source},
		sPublish:                     &ClientSPublishMethod{source: source},
		setRange:                     &ClientSetRangeMethod{source: source},
		vAddWithArgs:                 &ClientVAddWithArgsMethod{source: source},
		fTSynUpdate:                  &ClientFTSynUpdateMethod{source: source},
		objectRefCount:               &ClientObjectRefCountMethod{source: source},
		zRangeArgsWithScores:         &ClientZRangeArgsWithScoresMethod{source: source},
		jSONForget:                   &ClientJSONForgetMethod{source: source},
		bFMExists:                    &ClientBFMExistsMethod{source: source},
		pipelined:                    &ClientPipelinedMethod{source: source},
		sScan:                        &ClientSScanMethod{source: source},
		commandGetKeysAndFlags:       &ClientCommandGetKeysAndFlagsMethod{source: source},
		tSDecrBy:                     &ClientTSDecrByMethod{source: source},
		fTCursorDel:                  &ClientFTCursorDelMethod{source: source},
		setArgs:                      &ClientSetArgsMethod{source: source},
		xRangeN:                      &ClientXRangeNMethod{source: source},
		xPendingExt:                  &ClientXPendingExtMethod{source: source},
		vSimWithArgsWithScores:       &ClientVSimWithArgsWithScoresMethod{source: source},
		hIncrByFloat:                 &ClientHIncrByFloatMethod{source: source},
		bitPosSpan:                   &ClientBitPosSpanMethod{source: source},
		zAddXX:                       &ClientZAddXXMethod{source: source},
		dBSize:                       &ClientDBSizeMethod{source: source},
		zPopMin:                      &ClientZPopMinMethod{source: source},
		cFAddNX:                      &ClientCFAddNXMethod{source: source},
		zInterWithScores:             &ClientZInterWithScoresMethod{source: source},
		clusterMyShardID:             &ClientClusterMyShardIDMethod{source: source},
		xPending:                     &ClientXPendingMethod{source: source},
		functionLoad:                 &ClientFunctionLoadMethod{source: source},
		fTDictDel:                    &ClientFTDictDelMethod{source: source},
		tDigestTrimmedMean:           &ClientTDigestTrimmedMeanMethod{source: source},
		zAddArgs:                     &ClientZAddArgsMethod{source: source},
		readOnly:                     &ClientReadOnlyMethod{source: source},
		bFExists:                     &ClientBFExistsMethod{source: source},
		sUnion:                       &ClientSUnionMethod{source: source},
		jSONGet:                      &ClientJSONGetMethod{source: source},
		newAggregateBuilder:          &ClientNewAggregateBuilderMethod{source: source},
		aCLDelUser:                   &ClientACLDelUserMethod{source: source},
		hPersist:                     &ClientHPersistMethod{source: source},
		clusterDelSlotsRange:         &ClientClusterDelSlotsRangeMethod{source: source},
		tSMAdd:                       &ClientTSMAddMethod{source: source},
		zRemRangeByScore:             &ClientZRemRangeByScoreMethod{source: source},
		vInfo:                        &ClientVInfoMethod{source: source},
		zRangeByScore:                &ClientZRangeByScoreMethod{source: source},
		sRandMember:                  &ClientSRandMemberMethod{source: source},
		xGroupDelConsumer:            &ClientXGroupDelConsumerMethod{source: source},
		rPop:                         &ClientRPopMethod{source: source},
		hRandFieldWithValues:         &ClientHRandFieldWithValuesMethod{source: source},
		zRevRangeWithScores:          &ClientZRevRangeWithScoresMethod{source: source},
		lRange:                       &ClientLRangeMethod{source: source},
		hExpireAt:                    &ClientHExpireAtMethod{source: source},
		fTSynDump:                    &ClientFTSynDumpMethod{source: source},
		tDigestQuantile:              &ClientTDigestQuantileMethod{source: source},
		scriptExists:                 &ClientScriptExistsMethod{source: source},
		aCLLogReset:                  &ClientACLLogResetMethod{source: source},
		watch:                        &ClientWatchMethod{source: source},
		bitPos:                       &ClientBitPosMethod{source: source},
		hPExpire:                     &ClientHPExpireMethod{source: source},
		hScan:                        &ClientHScanMethod{source: source},
		hSetNX:                       &ClientHSetNXMethod{source: source},
		aCLDryRun:                    &ClientACLDryRunMethod{source: source},
		bFInfoCapacity:               &ClientBFInfoCapacityMethod{source: source},
		zAddLT:                       &ClientZAddLTMethod{source: source},
		geoSearchStore:               &ClientGeoSearchStoreMethod{source: source},
		clusterAddSlotsRange:         &ClientClusterAddSlotsRangeMethod{source: source},
		xGroupSetID:                  &ClientXGroupSetIDMethod{source: source},
		unlink:                       &ClientUnlinkMethod{source: source},
		zRevRange:                    &ClientZRevRangeMethod{source: source},
		configResetStat:              &ClientConfigResetStatMethod{source: source},
		sort:                         &ClientSortMethod{source: source},
		pipeline:                     &ClientPipelineMethod{source: source},
		xInfoStream:                  &ClientXInfoStreamMethod{source: source},
		pExpireTime:                  &ClientPExpireTimeMethod{source: source},
		jSONClear:                    &ClientJSONClearMethod{source: source},
		vSimWithArgs:                 &ClientVSimWithArgsMethod{source: source},
		jSONNumIncrBy:                &ClientJSONNumIncrByMethod{source: source},
		lTrim:                        &ClientLTrimMethod{source: source},
		expireNX:                     &ClientExpireNXMethod{source: source},
		lPushX:                       &ClientLPushXMethod{source: source},
		dump:                         &ClientDumpMethod{source: source},
		expireXX:                     &ClientExpireXXMethod{source: source},
		scriptFlush:                  &ClientScriptFlushMethod{source: source},
		cFScanDump:                   &ClientCFScanDumpMethod{source: source},
		topKReserve:                  &ClientTopKReserveMethod{source: source},
		pSubscribe:                   &ClientPSubscribeMethod{source: source},
		tDigestMin:                   &ClientTDigestMinMethod{source: source},
		tSInfo:                       &ClientTSInfoMethod{source: source},
		hExpireAtWithArgs:            &ClientHExpireAtWithArgsMethod{source: source},
		zDiff:                        &ClientZDiffMethod{source: source},
		jSONArrIndexWithArgs:         &ClientJSONArrIndexWithArgsMethod{source: source},
		hPExpireWithArgs:             &ClientHPExpireWithArgsMethod{source: source},
		lInsertAfter:                 &ClientLInsertAfterMethod{source: source},
		tSDel:                        &ClientTSDelMethod{source: source},
		vSetAttr:                     &ClientVSetAttrMethod{source: source},
		slaveOf:                      &ClientSlaveOfMethod{source: source},
		topKReserveWithOptions:       &ClientTopKReserveWithOptionsMethod{source: source},
		hPExpireAtWithArgs:           &ClientHPExpireAtWithArgsMethod{source: source},
		pFCount:                      &ClientPFCountMethod{source: source},
		xAckDel:                      &ClientXAckDelMethod{source: source},
		hGetEXWithArgs:               &ClientHGetEXWithArgsMethod{source: source},
		sRem:                         &ClientSRemMethod{source: source},
		zInterCard:                   &ClientZInterCardMethod{source: source},
		geoAdd:                       &ClientGeoAddMethod{source: source},
		newDropIndexBuilder:          &ClientNewDropIndexBuilderMethod{source: source},
		cFInfo:                       &ClientCFInfoMethod{source: source},
		shutdownNoSave:               &ClientShutdownNoSaveMethod{source: source},
		fTSearch:                     &ClientFTSearchMethod{source: source},
		fTInfo:                       &ClientFTInfoMethod{source: source},
		lCS:                          &ClientLCSMethod{source: source},
		randomKey:                    &ClientRandomKeyMethod{source: source},
		incr:                         &ClientIncrMethod{source: source},
		zRangeArgs:                   &ClientZRangeArgsMethod{source: source},
		rPushX:                       &ClientRPushXMethod{source: source},
		xTrimMaxLenApproxMode:        &ClientXTrimMaxLenApproxModeMethod{source: source},
		tSCreate:                     &ClientTSCreateMethod{source: source},
		clientKill:                   &ClientClientKillMethod{source: source},
		bFInfoExpansion:              &ClientBFInfoExpansionMethod{source: source},
		pubSubShardNumSub:            &ClientPubSubShardNumSubMethod{source: source},
		sortStore:                    &ClientSortStoreMethod{source: source},
		lastSave:                     &ClientLastSaveMethod{source: source},
		newSpellCheckBuilder:         &ClientNewSpellCheckBuilderMethod{source: source},
		flushAll:                     &ClientFlushAllMethod{source: source},
		renameNX:                     &ClientRenameNXMethod{source: source},
		lInsert:                      &ClientLInsertMethod{source: source},
		evalRO:                       &ClientEvalROMethod{source: source},
		rPopLPush:                    &ClientRPopLPushMethod{source: source},
		_type:                        &ClientTypeMethod{source: source},
		zScan:                        &ClientZScanMethod{source: source},
		lPop:                         &ClientLPopMethod{source: source},
		topKAdd:                      &ClientTopKAddMethod{source: source},
		string:                       &ClientStringMethod{source: source},
		fTDropIndexWithArgs:          &ClientFTDropIndexWithArgsMethod{source: source},
		zRevRangeByScoreWithScores:   &ClientZRevRangeByScoreWithScoresMethod{source: source},
		tSCreateWithArgs:             &ClientTSCreateWithArgsMethod{source: source},
		xTrimMinID:                   &ClientXTrimMinIDMethod{source: source},
		clusterMeet:                  &ClientClusterMeetMethod{source: source},
		flushDBAsync:                 &ClientFlushDBAsyncMethod{source: source},
		set:                          &ClientSetMethod{source: source},
		getRange:                     &ClientGetRangeMethod{source: source},
		fTExplainCli:                 &ClientFTExplainCliMethod{source: source},
		aCLSetUser:                   &ClientACLSetUserMethod{source: source},
		clusterSaveConfig:            &ClientClusterSaveConfigMethod{source: source},
		tSMRevRangeWithArgs:          &ClientTSMRevRangeWithArgsMethod{source: source},
		save:                         &ClientSaveMethod{source: source},
		topKIncrBy:                   &ClientTopKIncrByMethod{source: source},
		clusterForget:                &ClientClusterForgetMethod{source: source},
		zRemRangeByRank:              &ClientZRemRangeByRankMethod{source: source},
		xAck:                         &ClientXAckMethod{source: source},
		xAutoClaim:                   &ClientXAutoClaimMethod{source: source},
		functionDump:                 &ClientFunctionDumpMethod{source: source},
		functionKill:                 &ClientFunctionKillMethod{source: source},
		getEx:                        &ClientGetExMethod{source: source},
		hPExpireAt:                   &ClientHPExpireAtMethod{source: source},
		fTAliasDel:                   &ClientFTAliasDelMethod{source: source},
		tDigestByRank:                &ClientTDigestByRankMethod{source: source},
		commandGetKeys:               &ClientCommandGetKeysMethod{source: source},
		newCursorBuilder:             &ClientNewCursorBuilderMethod{source: source},
		clusterCountKeysInSlot:       &ClientClusterCountKeysInSlotMethod{source: source},
		waitAOF:                      &ClientWaitAOFMethod{source: source},
		functionFlush:                &ClientFunctionFlushMethod{source: source},
		sDiff:                        &ClientSDiffMethod{source: source},
		fCallRo:                      &ClientFCallRoMethod{source: source},
		conn:                         &ClientConnMethod{source: source},
		poolStats:                    &ClientPoolStatsMethod{source: source},
	}
}

type ClientClass struct {
	node.Node
	source                       *v9src.Client
	pFCount                      data.Method
	persist                      data.Method
	hExists                      data.Method
	bFReserveWithArgs            data.Method
	xTrimMaxLenApprox            data.Method
	exists                       data.Method
	geoAdd                       data.Method
	tDigestQuantile              data.Method
	topKCount                    data.Method
	fTInfo                       data.Method
	tSIncrBy                     data.Method
	quit                         data.Method
	rPopLPush                    data.Method
	scan                         data.Method
	tSMAdd                       data.Method
	sortInterfaces               data.Method
	newDropIndexBuilder          data.Method
	bitOpOr                      data.Method
	objectIdleTime               data.Method
	echo                         data.Method
	options                      data.Method
	fTDictDel                    data.Method
	hGetEXWithArgs               data.Method
	fTDropIndex                  data.Method
	tDigestMin                   data.Method
	tDigestMerge                 data.Method
	clientUnblock                data.Method
	restore                      data.Method
	rPopCount                    data.Method
	zRange                       data.Method
	expireNX                     data.Method
	fTCursorDel                  data.Method
	clientUnblockWithError       data.Method
	xTrimMinIDApprox             data.Method
	pubSubChannels               data.Method
	bitFieldRO                   data.Method
	bFMAdd                       data.Method
	hIncrByFloat                 data.Method
	zDiffWithScores              data.Method
	clientPause                  data.Method
	zPopMin                      data.Method
	bFInfoCapacity               data.Method
	lRange                       data.Method
	tSMRange                     data.Method
	pTTL                         data.Method
	zRemRangeByRank              data.Method
	lPos                         data.Method
	fTDropIndexWithArgs          data.Method
	zInterWithScores             data.Method
	functionFlush                data.Method
	expireLT                     data.Method
	vInfo                        data.Method
	tDigestRevRank               data.Method
	jSONToggle                   data.Method
	sPopN                        data.Method
	bFAdd                        data.Method
	set                          data.Method
	xGroupSetID                  data.Method
	topKReserve                  data.Method
	rPushX                       data.Method
	jSONDebugMemory              data.Method
	zMScore                      data.Method
	tDigestCreateWithCompression data.Method
	sPublish                     data.Method
	xRange                       data.Method
	jSONArrAppend                data.Method
	poolStats                    data.Method
	zUnionStore                  data.Method
	zRangeStore                  data.Method
	cFAddNX                      data.Method
	lInsertBefore                data.Method
	xGroupCreateMkStream         data.Method
	sMove                        data.Method
	vSimWithArgsWithScores       data.Method
	vRem                         data.Method
	clusterDelSlots              data.Method
	zDiff                        data.Method
	clientList                   data.Method
	commandGetKeys               data.Method
	clusterSlaves                data.Method
	scriptKill                   data.Method
	hSetNX                       data.Method
	aCLDelUser                   data.Method
	bitOpAndOr                   data.Method
	bRPopLPush                   data.Method
	pSubscribe                   data.Method
	geoSearch                    data.Method
	migrate                      data.Method
	zAddArgsIncr                 data.Method
	xGroupCreate                 data.Method
	jSONArrInsert                data.Method
	mSetNX                       data.Method
	bLMPop                       data.Method
	bFInfoItems                  data.Method
	xGroupDestroy                data.Method
	tDigestMax                   data.Method
	shutdown                     data.Method
	tDigestReset                 data.Method
	hVals                        data.Method
	xReadStreams                 data.Method
	pipeline                     data.Method
	getDel                       data.Method
	vSetAttr                     data.Method
	clientInfo                   data.Method
	newDictBuilder               data.Method
	sInterStore                  data.Method
	tSMRevRangeWithArgs          data.Method
	bitOpOne                     data.Method
	expire                       data.Method
	txPipelined                  data.Method
	commandList                  data.Method
	hSet                         data.Method
	functionDelete               data.Method
	time                         data.Method
	bitOpNot                     data.Method
	flushDB                      data.Method
	cFExists                     data.Method
	pExpireTime                  data.Method
	topKList                     data.Method
	functionLoadReplace          data.Method
	jSONSetMode                  data.Method
	jSONArrLen                   data.Method
	pExpireAt                    data.Method
	tSAlter                      data.Method
	bFInfoSize                   data.Method
	tSRevRangeWithArgs           data.Method
	jSONObjLen                   data.Method
	topKAdd                      data.Method
	cFInsert                     data.Method
	vSim                         data.Method
	hPExpireAtWithArgs           data.Method
	xAutoClaim                   data.Method
	xAckDel                      data.Method
	zRangeWithScores             data.Method
	xRevRange                    data.Method
	hSetEXWithArgs               data.Method
	pFMerge                      data.Method
	incrByFloat                  data.Method
	zRemRangeByScore             data.Method
	pExpire                      data.Method
	clientKillByFilter           data.Method
	clusterResetHard             data.Method
	append                       data.Method
	lInsertAfter                 data.Method
	keys                         data.Method
	lRem                         data.Method
	conn                         data.Method
	clusterKeySlot               data.Method
	vAdd                         data.Method
	setEx                        data.Method
	addHook                      data.Method
	tSRange                      data.Method
	rename                       data.Method
	scanType                     data.Method
	newAliasBuilder              data.Method
	bLMove                       data.Method
	clusterNodes                 data.Method
	zUnion                       data.Method
	zLexCount                    data.Method
	bLPop                        data.Method
	ping                         data.Method
	newCreateIndexBuilder        data.Method
	hPTTL                        data.Method
	bFInfoArg                    data.Method
	mSet                         data.Method
	readWrite                    data.Method
	clientID                     data.Method
	jSONArrIndexWithArgs         data.Method
	tDigestCDF                   data.Method
	bitPosSpan                   data.Method
	tSInfoWithArgs               data.Method
	fTSearchWithArgs             data.Method
	clusterSaveConfig            data.Method
	vLinks                       data.Method
	zRevRangeByScore             data.Method
	fTCreate                     data.Method
	hGetAll                      data.Method
	vGetAttr                     data.Method
	bFLoadChunk                  data.Method
	rPop                         data.Method
	cMSQuery                     data.Method
	sPop                         data.Method
	lMPop                        data.Method
	zIncrBy                      data.Method
	zRevRangeByScoreWithScores   data.Method
	bZMPop                       data.Method
	cMSIncrBy                    data.Method
	zRandMember                  data.Method
	bFScanDump                   data.Method
	jSONType                     data.Method
	jSONMSet                     data.Method
	lPopCount                    data.Method
	cFInsertNX                   data.Method
	clusterResetSoft             data.Method
	eval                         data.Method
	hDel                         data.Method
	hRandFieldWithValues         data.Method
	evalRO                       data.Method
	tSRevRange                   data.Method
	_type                        data.Method
	fCall                        data.Method
	jSONArrTrim                  data.Method
	pipelined                    data.Method
	newSearchInfoBuilder         data.Method
	fTSynDump                    data.Method
	functionStats                data.Method
	tSAdd                        data.Method
	bFInfo                       data.Method
	copy                         data.Method
	hMGet                        data.Method
	cFDel                        data.Method
	newTagValsBuilder            data.Method
	sIsMember                    data.Method
	hExpireTime                  data.Method
	xClaim                       data.Method
	bFInfoFilters                data.Method
	functionLoad                 data.Method
	tSCreate                     data.Method
	vRandMember                  data.Method
	xRead                        data.Method
	vSimWithScores               data.Method
	zRevRangeByLex               data.Method
	hPExpireWithArgs             data.Method
	topKIncrBy                   data.Method
	xInfoConsumers               data.Method
	cFAdd                        data.Method
	lPosCount                    data.Method
	fTSearch                     data.Method
	zRank                        data.Method
	hPersist                     data.Method
	fTAliasUpdate                data.Method
	close                        data.Method
	configSet                    data.Method
	geoSearchLocation            data.Method
	xRevRangeN                   data.Method
	fTAggregateWithArgs          data.Method
	zUnionWithScores             data.Method
	jSONObjKeys                  data.Method
	vCard                        data.Method
	functionList                 data.Method
	sync                         data.Method
	sInter                       data.Method
	cMSInitByProb                data.Method
	fTConfigGet                  data.Method
	jSONArrTrimWithArgs          data.Method
	xAdd                         data.Method
	strLen                       data.Method
	functionRestore              data.Method
	cFReserveExpansion           data.Method
	clusterInfo                  data.Method
	jSONArrPop                   data.Method
	waitAOF                      data.Method
	fTConfigSet                  data.Method
	clusterSlots                 data.Method
	zMPop                        data.Method
	cFMExists                    data.Method
	hRandField                   data.Method
	sSubscribe                   data.Method
	vSimWithArgs                 data.Method
	do                           data.Method
	tSCreateRule                 data.Method
	zAddLT                       data.Method
	clusterCountKeysInSlot       data.Method
	hStrLen                      data.Method
	monitor                      data.Method
	restoreReplace               data.Method
	scriptLoad                   data.Method
	lInsert                      data.Method
	sMIsMember                   data.Method
	vEmb                         data.Method
	tSDecrByWithArgs             data.Method
	jSONStrAppend                data.Method
	slowLogGet                   data.Method
	lPop                         data.Method
	jSONClear                    data.Method
	xPendingExt                  data.Method
	tDigestCreate                data.Method
	wait                         data.Method
	zRandMemberWithScores        data.Method
	sAdd                         data.Method
	lLen                         data.Method
	xInfoStream                  data.Method
	xGroupDelConsumer            data.Method
	xAck                         data.Method
	xRangeN                      data.Method
	hExpireAt                    data.Method
	clusterLinks                 data.Method
	bitOpAnd                     data.Method
	hKeys                        data.Method
	hPExpireAt                   data.Method
	fTTagVals                    data.Method
	evalSha                      data.Method
	incrBy                       data.Method
	newSynUpdateBuilder          data.Method
	sortStore                    data.Method
	hScan                        data.Method
	vClearAttributes             data.Method
	getSet                       data.Method
	sortRO                       data.Method
	readOnly                     data.Method
	geoHash                      data.Method
	hExpireWithArgs              data.Method
	hScanNoValues                data.Method
	zScore                       data.Method
	hPExpireTime                 data.Method
	tTL                          data.Method
	hGet                         data.Method
	zAddNX                       data.Method
	jSONSet                      data.Method
	lSet                         data.Method
	fTCursorRead                 data.Method
	watch                        data.Method
	rPush                        data.Method
	xTrimMaxLenMode              data.Method
	xDelEx                       data.Method
	clusterMeet                  data.Method
	fTExplainCli                 data.Method
	process                      data.Method
	move                         data.Method
	clusterAddSlots              data.Method
	zRankWithScore               data.Method
	shutdownSave                 data.Method
	flushDBAsync                 data.Method
	topKListWithCount            data.Method
	clientGetName                data.Method
	getRange                     data.Method
	bgSave                       data.Method
	zRevRank                     data.Method
	fTDictAdd                    data.Method
	string                       data.Method
	jSONMSetArgs                 data.Method
	aCLLogReset                  data.Method
	fTSynUpdate                  data.Method
	flushAll                     data.Method
	fCallRo                      data.Method
	clusterReplicate             data.Method
	renameNX                     data.Method
	newSpellCheckBuilder         data.Method
	aCLCat                       data.Method
	geoSearchStore               data.Method
	zScan                        data.Method
	tSCreateRuleWithArgs         data.Method
	clusterGetKeysInSlot         data.Method
	xClaimJustID                 data.Method
	aCLCatArgs                   data.Method
	newCursorBuilder             data.Method
	bZPopMin                     data.Method
	newExplainBuilder            data.Method
	zRevRangeWithScores          data.Method
	save                         data.Method
	bitCount                     data.Method
	cFLoadChunk                  data.Method
	hTTL                         data.Method
	functionDump                 data.Method
	zRevRange                    data.Method
	functionFlushAsync           data.Method
	objectFreq                   data.Method
	setNX                        data.Method
	hMSet                        data.Method
	clusterAddSlotsRange         data.Method
	topKInfo                     data.Method
	bFExists                     data.Method
	zRangeByScore                data.Method
	bFReserveExpansion           data.Method
	zRevRankWithScore            data.Method
	fTSynUpdateWithArgs          data.Method
	sUnion                       data.Method
	tSIncrByWithArgs             data.Method
	cFReserveMaxIterations       data.Method
	geoDist                      data.Method
	configRewrite                data.Method
	clientUnpause                data.Method
	sUnionStore                  data.Method
	setBit                       data.Method
	bFReserve                    data.Method
	info                         data.Method
	moduleLoadex                 data.Method
	jSONGetWithArgs              data.Method
	zRangeByLex                  data.Method
	tDigestInfo                  data.Method
	jSONStrLen                   data.Method
	zRem                         data.Method
	dBSize                       data.Method
	cFInfo                       data.Method
	hGetDel                      data.Method
	fT_List                      data.Method
	clusterMyShardID             data.Method
	cMSMergeWithWeight           data.Method
	clientKill                   data.Method
	fTSpellCheck                 data.Method
	geoRadiusStore               data.Method
	sRandMember                  data.Method
	sInterCard                   data.Method
	mGet                         data.Method
	sMembersMap                  data.Method
	xInfoGroups                  data.Method
	bitField                     data.Method
	sDiff                        data.Method
	jSONArrIndex                 data.Method
	scriptFlush                  data.Method
	withTimeout                  data.Method
	geoRadiusByMember            data.Method
	cFScanDump                   data.Method
	sDiffStore                   data.Method
	txPipeline                   data.Method
	tDigestByRank                data.Method
	sort                         data.Method
	tSInfo                       data.Method
	vAddWithArgs                 data.Method
	zRangeByScoreWithScores      data.Method
	configGet                    data.Method
	zInterCard                   data.Method
	tSAddWithArgs                data.Method
	lastSave                     data.Method
	xDel                         data.Method
	bitPos                       data.Method
	bFMExists                    data.Method
	clusterMyID                  data.Method
	clusterDelSlotsRange         data.Method
	bZPopMax                     data.Method
	aCLSetUser                   data.Method
	jSONMGet                     data.Method
	aCLLog                       data.Method
	pubSubShardChannels          data.Method
	bitOpDiff1                   data.Method
	lIndex                       data.Method
	configResetStat              data.Method
	aCLList                      data.Method
	decrBy                       data.Method
	tSDel                        data.Method
	functionKill                 data.Method
	tDigestRank                  data.Method
	xTrimMinIDMode               data.Method
	jSONNumIncrBy                data.Method
	zCard                        data.Method
	bgRewriteAOF                 data.Method
	fTAliasAdd                   data.Method
	sCard                        data.Method
	xTrimMaxLen                  data.Method
	expireAt                     data.Method
	incr                         data.Method
	xTrimMaxLenApproxMode        data.Method
	zCount                       data.Method
	cFReserveWithArgs            data.Method
	memoryUsage                  data.Method
	fTExplainWithArgs            data.Method
	command                      data.Method
	tDigestAdd                   data.Method
	vLinksWithScores             data.Method
	pubSubShardNumSub            data.Method
	tSGet                        data.Method
	zInterStore                  data.Method
	flushAllAsync                data.Method
	zAddXX                       data.Method
	zAddArgs                     data.Method
	hIncrBy                      data.Method
	cMSInitByDim                 data.Method
	cFReserveBucketSize          data.Method
	objectRefCount               data.Method
	randomKey                    data.Method
	lPushX                       data.Method
	tDigestByRevRank             data.Method
	bFInfoExpansion              data.Method
	xTrimMinIDApproxMode         data.Method
	touch                        data.Method
	jSONForget                   data.Method
	geoRadiusByMemberStore       data.Method
	dump                         data.Method
	tSRangeWithArgs              data.Method
	zInter                       data.Method
	tSDeleteRule                 data.Method
	fTAggregate                  data.Method
	sRandMemberN                 data.Method
	xInfoStreamFull              data.Method
	pFAdd                        data.Method
	hPExpire                     data.Method
	setArgs                      data.Method
	fTAliasDel                   data.Method
	tSGetWithArgs                data.Method
	get                          data.Method
	infoMap                      data.Method
	xGroupCreateConsumer         data.Method
	pubSubNumPat                 data.Method
	bRPop                        data.Method
	fTExplain                    data.Method
	topKQuery                    data.Method
	bitOpXor                     data.Method
	sScan                        data.Method
	cMSMerge                     data.Method
	lTrim                        data.Method
	zAdd                         data.Method
	sRem                         data.Method
	decr                         data.Method
	bFCard                       data.Method
	clusterCountFailureReports   data.Method
	getEx                        data.Method
	cFReserve                    data.Method
	zRangeArgs                   data.Method
	zDiffStore                   data.Method
	expireTime                   data.Method
	xAutoClaimJustID             data.Method
	scriptExists                 data.Method
	jSONDel                      data.Method
	hSetEX                       data.Method
	zRemRangeByLex               data.Method
	hExpireAtWithArgs            data.Method
	zAddGT                       data.Method
	vRandMemberCount             data.Method
	tSMGet                       data.Method
	bFInsert                     data.Method
	topKReserveWithOptions       data.Method
	zRangeArgsWithScores         data.Method
	clusterForget                data.Method
	unlink                       data.Method
	lCS                          data.Method
	del                          data.Method
	xLen                         data.Method
	objectEncoding               data.Method
	newSearchBuilder             data.Method
	lPush                        data.Method
	shutdownNoSave               data.Method
	debugObject                  data.Method
	tDigestTrimmedMean           data.Method
	bFReserveNonScaling          data.Method
	commandGetKeysAndFlags       data.Method
	subscribe                    data.Method
	clusterShards                data.Method
	cFCount                      data.Method
	geoPos                       data.Method
	aCLDryRun                    data.Method
	fTAlter                      data.Method
	publish                      data.Method
	hExpire                      data.Method
	newAggregateBuilder          data.Method
	hGetEX                       data.Method
	setXX                        data.Method
	pubSubNumSub                 data.Method
	xReadGroup                   data.Method
	tSCreateWithArgs             data.Method
	slaveOf                      data.Method
	bitOpDiff                    data.Method
	xTrimMinID                   data.Method
	getBit                       data.Method
	geoRadius                    data.Method
	clusterFailover              data.Method
	xPending                     data.Method
	tSMGetWithArgs               data.Method
	tSMRevRange                  data.Method
	hLen                         data.Method
	jSONGet                      data.Method
	lMove                        data.Method
	jSONMerge                    data.Method
	tSQueryIndex                 data.Method
	fTDictDump                   data.Method
	expireGT                     data.Method
	expireXX                     data.Method
	sMembers                     data.Method
	tSMRangeWithArgs             data.Method
	evalShaRO                    data.Method
	cMSInfo                      data.Method
	setRange                     data.Method
	tSDecrBy                     data.Method
	zPopMax                      data.Method
	fTSpellCheckWithArgs         data.Method
	vDim                         data.Method
}

func (s *ClientClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewClientClassFrom(&v9src.Client{}), ctx.CreateBaseContext()), nil
}

func (s *ClientClass) GetName() string         { return "redis\\Client" }
func (s *ClientClass) GetExtend() *string      { return nil }
func (s *ClientClass) GetImplements() []string { return nil }
func (s *ClientClass) AsString() string        { return "Client{}" }
func (s *ClientClass) GetSource() any          { return s.source }
func (s *ClientClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "jSONArrLen":
		return s.jSONArrLen, true
	case "waitAOF":
		return s.waitAOF, true
	case "hDel":
		return s.hDel, true
	case "bRPop":
		return s.bRPop, true
	case "migrate":
		return s.migrate, true
	case "scriptKill":
		return s.scriptKill, true
	case "scriptExists":
		return s.scriptExists, true
	case "tDigestRevRank":
		return s.tDigestRevRank, true
	case "hExists":
		return s.hExists, true
	case "quit":
		return s.quit, true
	case "jSONType":
		return s.jSONType, true
	case "fTAggregateWithArgs":
		return s.fTAggregateWithArgs, true
	case "hExpireAtWithArgs":
		return s.hExpireAtWithArgs, true
	case "geoHash":
		return s.geoHash, true
	case "clientUnblockWithError":
		return s.clientUnblockWithError, true
	case "incr":
		return s.incr, true
	case "jSONSetMode":
		return s.jSONSetMode, true
	case "wait":
		return s.wait, true
	case "scanType":
		return s.scanType, true
	case "jSONClear":
		return s.jSONClear, true
	case "zPopMin":
		return s.zPopMin, true
	case "tSMRangeWithArgs":
		return s.tSMRangeWithArgs, true
	case "zMScore":
		return s.zMScore, true
	case "hPExpire":
		return s.hPExpire, true
	case "pTTL":
		return s.pTTL, true
	case "evalShaRO":
		return s.evalShaRO, true
	case "zScan":
		return s.zScan, true
	case "rPop":
		return s.rPop, true
	case "xRevRangeN":
		return s.xRevRangeN, true
	case "clusterSlots":
		return s.clusterSlots, true
	case "tDigestByRevRank":
		return s.tDigestByRevRank, true
	case "cFAddNX":
		return s.cFAddNX, true
	case "clusterResetSoft":
		return s.clusterResetSoft, true
	case "txPipelined":
		return s.txPipelined, true
	case "vRandMember":
		return s.vRandMember, true
	case "jSONMerge":
		return s.jSONMerge, true
	case "cFAdd":
		return s.cFAdd, true
	case "xInfoGroups":
		return s.xInfoGroups, true
	case "vInfo":
		return s.vInfo, true
	case "fTSynDump":
		return s.fTSynDump, true
	case "setEx":
		return s.setEx, true
	case "incrByFloat":
		return s.incrByFloat, true
	case "bitCount":
		return s.bitCount, true
	case "vRandMemberCount":
		return s.vRandMemberCount, true
	case "shutdown":
		return s.shutdown, true
	case "jSONArrInsert":
		return s.jSONArrInsert, true
	case "sIsMember":
		return s.sIsMember, true
	case "tDigestMerge":
		return s.tDigestMerge, true
	case "jSONForget":
		return s.jSONForget, true
	case "commandGetKeys":
		return s.commandGetKeys, true
	case "bLMPop":
		return s.bLMPop, true
	case "fTExplainCli":
		return s.fTExplainCli, true
	case "jSONStrAppend":
		return s.jSONStrAppend, true
	case "xPendingExt":
		return s.xPendingExt, true
	case "scan":
		return s.scan, true
	case "hExpireTime":
		return s.hExpireTime, true
	case "jSONArrPop":
		return s.jSONArrPop, true
	case "newSynUpdateBuilder":
		return s.newSynUpdateBuilder, true
	case "shutdownSave":
		return s.shutdownSave, true
	case "geoPos":
		return s.geoPos, true
	case "bFExists":
		return s.bFExists, true
	case "hGetEX":
		return s.hGetEX, true
	case "hSetEX":
		return s.hSetEX, true
	case "newSpellCheckBuilder":
		return s.newSpellCheckBuilder, true
	case "xClaim":
		return s.xClaim, true
	case "cFDel":
		return s.cFDel, true
	case "sPop":
		return s.sPop, true
	case "jSONSet":
		return s.jSONSet, true
	case "clientID":
		return s.clientID, true
	case "topKList":
		return s.topKList, true
	case "clusterForget":
		return s.clusterForget, true
	case "expireTime":
		return s.expireTime, true
	case "clusterDelSlotsRange":
		return s.clusterDelSlotsRange, true
	case "lLen":
		return s.lLen, true
	case "hRandField":
		return s.hRandField, true
	case "setRange":
		return s.setRange, true
	case "xDel":
		return s.xDel, true
	case "tSRevRangeWithArgs":
		return s.tSRevRangeWithArgs, true
	case "pubSubNumPat":
		return s.pubSubNumPat, true
	case "hScanNoValues":
		return s.hScanNoValues, true
	case "topKAdd":
		return s.topKAdd, true
	case "zRevRangeByScore":
		return s.zRevRangeByScore, true
	case "fTSearchWithArgs":
		return s.fTSearchWithArgs, true
	case "tSRevRange":
		return s.tSRevRange, true
	case "setXX":
		return s.setXX, true
	case "jSONArrAppend":
		return s.jSONArrAppend, true
	case "hRandFieldWithValues":
		return s.hRandFieldWithValues, true
	case "zInterWithScores":
		return s.zInterWithScores, true
	case "sync":
		return s.sync, true
	case "poolStats":
		return s.poolStats, true
	case "bFScanDump":
		return s.bFScanDump, true
	case "mGet":
		return s.mGet, true
	case "hExpire":
		return s.hExpire, true
	case "functionList":
		return s.functionList, true
	case "rPush":
		return s.rPush, true
	case "clusterCountKeysInSlot":
		return s.clusterCountKeysInSlot, true
	case "topKQuery":
		return s.topKQuery, true
	case "topKReserveWithOptions":
		return s.topKReserveWithOptions, true
	case "jSONArrTrim":
		return s.jSONArrTrim, true
	case "sUnion":
		return s.sUnion, true
	case "zDiff":
		return s.zDiff, true
	case "mSetNX":
		return s.mSetNX, true
	case "zRandMember":
		return s.zRandMember, true
	case "zUnion":
		return s.zUnion, true
	case "zRangeStore":
		return s.zRangeStore, true
	case "bRPopLPush":
		return s.bRPopLPush, true
	case "expireLT":
		return s.expireLT, true
	case "zRemRangeByLex":
		return s.zRemRangeByLex, true
	case "debugObject":
		return s.debugObject, true
	case "lPush":
		return s.lPush, true
	case "fTSpellCheck":
		return s.fTSpellCheck, true
	case "move":
		return s.move, true
	case "lRange":
		return s.lRange, true
	case "jSONDebugMemory":
		return s.jSONDebugMemory, true
	case "lMPop":
		return s.lMPop, true
	case "getRange":
		return s.getRange, true
	case "lInsertBefore":
		return s.lInsertBefore, true
	case "topKIncrBy":
		return s.topKIncrBy, true
	case "time":
		return s.time, true
	case "zLexCount":
		return s.zLexCount, true
	case "tSGet":
		return s.tSGet, true
	case "bFInsert":
		return s.bFInsert, true
	case "tDigestCDF":
		return s.tDigestCDF, true
	case "geoRadiusByMember":
		return s.geoRadiusByMember, true
	case "exists":
		return s.exists, true
	case "zRankWithScore":
		return s.zRankWithScore, true
	case "xReadStreams":
		return s.xReadStreams, true
	case "randomKey":
		return s.randomKey, true
	case "clusterMyID":
		return s.clusterMyID, true
	case "fTConfigGet":
		return s.fTConfigGet, true
	case "slaveOf":
		return s.slaveOf, true
	case "newDropIndexBuilder":
		return s.newDropIndexBuilder, true
	case "tSIncrByWithArgs":
		return s.tSIncrByWithArgs, true
	case "tDigestMax":
		return s.tDigestMax, true
	case "commandGetKeysAndFlags":
		return s.commandGetKeysAndFlags, true
	case "lPosCount":
		return s.lPosCount, true
	case "clusterSlaves":
		return s.clusterSlaves, true
	case "tSAdd":
		return s.tSAdd, true
	case "newCreateIndexBuilder":
		return s.newCreateIndexBuilder, true
	case "bFMExists":
		return s.bFMExists, true
	case "zInterStore":
		return s.zInterStore, true
	case "tDigestCreate":
		return s.tDigestCreate, true
	case "bitField":
		return s.bitField, true
	case "clusterDelSlots":
		return s.clusterDelSlots, true
	case "xTrimMaxLenMode":
		return s.xTrimMaxLenMode, true
	case "functionFlush":
		return s.functionFlush, true
	case "zRevRangeByLex":
		return s.zRevRangeByLex, true
	case "hMSet":
		return s.hMSet, true
	case "fTSpellCheckWithArgs":
		return s.fTSpellCheckWithArgs, true
	case "pExpireAt":
		return s.pExpireAt, true
	case "fTAliasAdd":
		return s.fTAliasAdd, true
	case "fCall":
		return s.fCall, true
	case "aCLCat":
		return s.aCLCat, true
	case "xTrimMinID":
		return s.xTrimMinID, true
	case "cFCount":
		return s.cFCount, true
	case "pFCount":
		return s.pFCount, true
	case "sortRO":
		return s.sortRO, true
	case "lPopCount":
		return s.lPopCount, true
	case "jSONArrTrimWithArgs":
		return s.jSONArrTrimWithArgs, true
	case "cFInsert":
		return s.cFInsert, true
	case "geoSearchLocation":
		return s.geoSearchLocation, true
	case "zRevRankWithScore":
		return s.zRevRankWithScore, true
	case "zRangeArgsWithScores":
		return s.zRangeArgsWithScores, true
	case "fTSynUpdateWithArgs":
		return s.fTSynUpdateWithArgs, true
	case "cFInsertNX":
		return s.cFInsertNX, true
	case "zInterCard":
		return s.zInterCard, true
	case "getDel":
		return s.getDel, true
	case "tTL":
		return s.tTL, true
	case "rPushX":
		return s.rPushX, true
	case "bFReserveExpansion":
		return s.bFReserveExpansion, true
	case "incrBy":
		return s.incrBy, true
	case "zRangeByScoreWithScores":
		return s.zRangeByScoreWithScores, true
	case "ping":
		return s.ping, true
	case "pubSubShardChannels":
		return s.pubSubShardChannels, true
	case "topKListWithCount":
		return s.topKListWithCount, true
	case "bFReserve":
		return s.bFReserve, true
	case "getEx":
		return s.getEx, true
	case "hGet":
		return s.hGet, true
	case "tSRangeWithArgs":
		return s.tSRangeWithArgs, true
	case "cMSIncrBy":
		return s.cMSIncrBy, true
	case "jSONGetWithArgs":
		return s.jSONGetWithArgs, true
	case "tDigestReset":
		return s.tDigestReset, true
	case "zUnionStore":
		return s.zUnionStore, true
	case "aCLList":
		return s.aCLList, true
	case "hScan":
		return s.hScan, true
	case "tSCreateRuleWithArgs":
		return s.tSCreateRuleWithArgs, true
	case "zAddArgs":
		return s.zAddArgs, true
	case "newCursorBuilder":
		return s.newCursorBuilder, true
	case "jSONStrLen":
		return s.jSONStrLen, true
	case "bFInfoArg":
		return s.bFInfoArg, true
	case "objectIdleTime":
		return s.objectIdleTime, true
	case "xAutoClaim":
		return s.xAutoClaim, true
	case "clusterInfo":
		return s.clusterInfo, true
	case "vLinksWithScores":
		return s.vLinksWithScores, true
	case "clusterFailover":
		return s.clusterFailover, true
	case "hGetEXWithArgs":
		return s.hGetEXWithArgs, true
	case "eval":
		return s.eval, true
	case "hIncrByFloat":
		return s.hIncrByFloat, true
	case "newSearchInfoBuilder":
		return s.newSearchInfoBuilder, true
	case "fTAliasDel":
		return s.fTAliasDel, true
	case "vSimWithArgs":
		return s.vSimWithArgs, true
	case "vRem":
		return s.vRem, true
	case "fTDictDel":
		return s.fTDictDel, true
	case "lTrim":
		return s.lTrim, true
	case "flushAll":
		return s.flushAll, true
	case "tSMAdd":
		return s.tSMAdd, true
	case "hPExpireTime":
		return s.hPExpireTime, true
	case "clientPause":
		return s.clientPause, true
	case "lInsertAfter":
		return s.lInsertAfter, true
	case "rPopLPush":
		return s.rPopLPush, true
	case "xRead":
		return s.xRead, true
	case "tSIncrBy":
		return s.tSIncrBy, true
	case "sDiff":
		return s.sDiff, true
	case "hKeys":
		return s.hKeys, true
	case "cFInfo":
		return s.cFInfo, true
	case "vAddWithArgs":
		return s.vAddWithArgs, true
	case "cFReserveMaxIterations":
		return s.cFReserveMaxIterations, true
	case "zMPop":
		return s.zMPop, true
	case "vLinks":
		return s.vLinks, true
	case "cFReserve":
		return s.cFReserve, true
	case "functionFlushAsync":
		return s.functionFlushAsync, true
	case "objectFreq":
		return s.objectFreq, true
	case "pubSubChannels":
		return s.pubSubChannels, true
	case "close":
		return s.close, true
	case "bitOpNot":
		return s.bitOpNot, true
	case "sPopN":
		return s.sPopN, true
	case "pExpireTime":
		return s.pExpireTime, true
	case "bFAdd":
		return s.bFAdd, true
	case "jSONDel":
		return s.jSONDel, true
	case "options":
		return s.options, true
	case "zUnionWithScores":
		return s.zUnionWithScores, true
	case "clusterKeySlot":
		return s.clusterKeySlot, true
	case "clusterShards":
		return s.clusterShards, true
	case "xGroupDestroy":
		return s.xGroupDestroy, true
	case "fTAlter":
		return s.fTAlter, true
	case "zRank":
		return s.zRank, true
	case "tSDecrBy":
		return s.tSDecrBy, true
	case "jSONArrIndex":
		return s.jSONArrIndex, true
	case "decrBy":
		return s.decrBy, true
	case "evalSha":
		return s.evalSha, true
	case "infoMap":
		return s.infoMap, true
	case "tSAlter":
		return s.tSAlter, true
	case "clientKill":
		return s.clientKill, true
	case "newSearchBuilder":
		return s.newSearchBuilder, true
	case "do":
		return s.do, true
	case "clusterNodes":
		return s.clusterNodes, true
	case "lPushX":
		return s.lPushX, true
	case "vGetAttr":
		return s.vGetAttr, true
	case "xTrimMinIDApprox":
		return s.xTrimMinIDApprox, true
	case "sRandMember":
		return s.sRandMember, true
	case "save":
		return s.save, true
	case "fTTagVals":
		return s.fTTagVals, true
	case "cFScanDump":
		return s.cFScanDump, true
	case "topKCount":
		return s.topKCount, true
	case "sRem":
		return s.sRem, true
	case "zCount":
		return s.zCount, true
	case "fTSynUpdate":
		return s.fTSynUpdate, true
	case "aCLCatArgs":
		return s.aCLCatArgs, true
	case "hMGet":
		return s.hMGet, true
	case "sSubscribe":
		return s.sSubscribe, true
	case "publish":
		return s.publish, true
	case "fTInfo":
		return s.fTInfo, true
	case "sPublish":
		return s.sPublish, true
	case "bFReserveNonScaling":
		return s.bFReserveNonScaling, true
	case "flushDB":
		return s.flushDB, true
	case "tDigestAdd":
		return s.tDigestAdd, true
	case "clusterAddSlotsRange":
		return s.clusterAddSlotsRange, true
	case "zCard":
		return s.zCard, true
	case "sAdd":
		return s.sAdd, true
	case "readWrite":
		return s.readWrite, true
	case "pExpire":
		return s.pExpire, true
	case "topKReserve":
		return s.topKReserve, true
	case "conn":
		return s.conn, true
	case "clusterMeet":
		return s.clusterMeet, true
	case "jSONToggle":
		return s.jSONToggle, true
	case "vSimWithArgsWithScores":
		return s.vSimWithArgsWithScores, true
	case "zRangeWithScores":
		return s.zRangeWithScores, true
	case "setNX":
		return s.setNX, true
	case "bZPopMin":
		return s.bZPopMin, true
	case "set":
		return s.set, true
	case "tDigestMin":
		return s.tDigestMin, true
	case "bitOpOr":
		return s.bitOpOr, true
	case "xGroupCreateConsumer":
		return s.xGroupCreateConsumer, true
	case "mSet":
		return s.mSet, true
	case "clusterCountFailureReports":
		return s.clusterCountFailureReports, true
	case "get":
		return s.get, true
	case "zAddNX":
		return s.zAddNX, true
	case "aCLSetUser":
		return s.aCLSetUser, true
	case "zRevRangeByScoreWithScores":
		return s.zRevRangeByScoreWithScores, true
	case "string":
		return s.string, true
	case "zRangeArgs":
		return s.zRangeArgs, true
	case "topKInfo":
		return s.topKInfo, true
	case "sortStore":
		return s.sortStore, true
	case "jSONObjKeys":
		return s.jSONObjKeys, true
	case "scriptFlush":
		return s.scriptFlush, true
	case "xClaimJustID":
		return s.xClaimJustID, true
	case "rename":
		return s.rename, true
	case "zAddGT":
		return s.zAddGT, true
	case "tSMGet":
		return s.tSMGet, true
	case "tSMRevRangeWithArgs":
		return s.tSMRevRangeWithArgs, true
	case "fTCreate":
		return s.fTCreate, true
	case "jSONGet":
		return s.jSONGet, true
	case "zInter":
		return s.zInter, true
	case "cMSInfo":
		return s.cMSInfo, true
	case "bitOpAnd":
		return s.bitOpAnd, true
	case "sInterStore":
		return s.sInterStore, true
	case "xTrimMaxLenApproxMode":
		return s.xTrimMaxLenApproxMode, true
	case "functionKill":
		return s.functionKill, true
	case "keys":
		return s.keys, true
	case "clientUnpause":
		return s.clientUnpause, true
	case "xInfoStream":
		return s.xInfoStream, true
	case "hExpireWithArgs":
		return s.hExpireWithArgs, true
	case "functionLoadReplace":
		return s.functionLoadReplace, true
	case "objectRefCount":
		return s.objectRefCount, true
	case "newAggregateBuilder":
		return s.newAggregateBuilder, true
	case "jSONArrIndexWithArgs":
		return s.jSONArrIndexWithArgs, true
	case "copy":
		return s.copy, true
	case "configResetStat":
		return s.configResetStat, true
	case "getSet":
		return s.getSet, true
	case "expire":
		return s.expire, true
	case "tSCreateRule":
		return s.tSCreateRule, true
	case "del":
		return s.del, true
	case "txPipeline":
		return s.txPipeline, true
	case "hPTTL":
		return s.hPTTL, true
	case "sCard":
		return s.sCard, true
	case "tDigestByRank":
		return s.tDigestByRank, true
	case "xRangeN":
		return s.xRangeN, true
	case "zRevRange":
		return s.zRevRange, true
	case "withTimeout":
		return s.withTimeout, true
	case "zIncrBy":
		return s.zIncrBy, true
	case "bitPos":
		return s.bitPos, true
	case "sort":
		return s.sort, true
	case "fTExplainWithArgs":
		return s.fTExplainWithArgs, true
	case "info":
		return s.info, true
	case "rPopCount":
		return s.rPopCount, true
	case "functionDelete":
		return s.functionDelete, true
	case "expireXX":
		return s.expireXX, true
	case "zPopMax":
		return s.zPopMax, true
	case "vAdd":
		return s.vAdd, true
	case "tSMRevRange":
		return s.tSMRevRange, true
	case "newAliasBuilder":
		return s.newAliasBuilder, true
	case "sInterCard":
		return s.sInterCard, true
	case "xPending":
		return s.xPending, true
	case "hExpireAt":
		return s.hExpireAt, true
	case "tSDeleteRule":
		return s.tSDeleteRule, true
	case "configSet":
		return s.configSet, true
	case "subscribe":
		return s.subscribe, true
	case "restoreReplace":
		return s.restoreReplace, true
	case "process":
		return s.process, true
	case "bgSave":
		return s.bgSave, true
	case "hIncrBy":
		return s.hIncrBy, true
	case "jSONMSetArgs":
		return s.jSONMSetArgs, true
	case "zRangeByScore":
		return s.zRangeByScore, true
	case "zRange":
		return s.zRange, true
	case "sUnionStore":
		return s.sUnionStore, true
	case "xInfoConsumers":
		return s.xInfoConsumers, true
	case "vCard":
		return s.vCard, true
	case "restore":
		return s.restore, true
	case "flushDBAsync":
		return s.flushDBAsync, true
	case "bitOpXor":
		return s.bitOpXor, true
	case "xTrimMaxLen":
		return s.xTrimMaxLen, true
	case "hTTL":
		return s.hTTL, true
	case "expireAt":
		return s.expireAt, true
	case "addHook":
		return s.addHook, true
	case "hStrLen":
		return s.hStrLen, true
	case "bFMAdd":
		return s.bFMAdd, true
	case "zAddArgsIncr":
		return s.zAddArgsIncr, true
	case "sInter":
		return s.sInter, true
	case "aCLLogReset":
		return s.aCLLogReset, true
	case "vSimWithScores":
		return s.vSimWithScores, true
	case "xGroupSetID":
		return s.xGroupSetID, true
	case "functionLoad":
		return s.functionLoad, true
	case "tSCreateWithArgs":
		return s.tSCreateWithArgs, true
	case "clusterGetKeysInSlot":
		return s.clusterGetKeysInSlot, true
	case "cMSMerge":
		return s.cMSMerge, true
	case "aCLLog":
		return s.aCLLog, true
	case "pubSubNumSub":
		return s.pubSubNumSub, true
	case "functionStats":
		return s.functionStats, true
	case "cFExists":
		return s.cFExists, true
	case "hPExpireAt":
		return s.hPExpireAt, true
	case "bFInfo":
		return s.bFInfo, true
	case "zRemRangeByRank":
		return s.zRemRangeByRank, true
	case "xAckDel":
		return s.xAckDel, true
	case "persist":
		return s.persist, true
	case "xInfoStreamFull":
		return s.xInfoStreamFull, true
	case "lRem":
		return s.lRem, true
	case "hGetDel":
		return s.hGetDel, true
	case "clusterLinks":
		return s.clusterLinks, true
	case "configRewrite":
		return s.configRewrite, true
	case "hSet":
		return s.hSet, true
	case "moduleLoadex":
		return s.moduleLoadex, true
	case "zRevRank":
		return s.zRevRank, true
	case "tSDel":
		return s.tSDel, true
	case "watch":
		return s.watch, true
	case "bitOpDiff1":
		return s.bitOpDiff1, true
	case "cFMExists":
		return s.cFMExists, true
	case "setArgs":
		return s.setArgs, true
	case "pubSubShardNumSub":
		return s.pubSubShardNumSub, true
	case "bitOpDiff":
		return s.bitOpDiff, true
	case "tSGetWithArgs":
		return s.tSGetWithArgs, true
	case "sortInterfaces":
		return s.sortInterfaces, true
	case "vSim":
		return s.vSim, true
	case "command":
		return s.command, true
	case "xTrimMinIDMode":
		return s.xTrimMinIDMode, true
	case "jSONMGet":
		return s.jSONMGet, true
	case "lCS":
		return s.lCS, true
	case "expireGT":
		return s.expireGT, true
	case "zAddXX":
		return s.zAddXX, true
	case "expireNX":
		return s.expireNX, true
	case "zDiffWithScores":
		return s.zDiffWithScores, true
	case "tDigestTrimmedMean":
		return s.tDigestTrimmedMean, true
	case "tDigestCreateWithCompression":
		return s.tDigestCreateWithCompression, true
	case "clusterReplicate":
		return s.clusterReplicate, true
	case "lInsert":
		return s.lInsert, true
	case "jSONMSet":
		return s.jSONMSet, true
	case "jSONNumIncrBy":
		return s.jSONNumIncrBy, true
	case "clusterAddSlots":
		return s.clusterAddSlots, true
	case "xTrimMaxLenApprox":
		return s.xTrimMaxLenApprox, true
	case "append":
		return s.append, true
	case "fT_List":
		return s.fT_List, true
	case "geoSearchStore":
		return s.geoSearchStore, true
	case "cMSQuery":
		return s.cMSQuery, true
	case "zRem":
		return s.zRem, true
	case "clusterResetHard":
		return s.clusterResetHard, true
	case "zAdd":
		return s.zAdd, true
	case "bLPop":
		return s.bLPop, true
	case "functionDump":
		return s.functionDump, true
	case "zRandMemberWithScores":
		return s.zRandMemberWithScores, true
	case "tDigestRank":
		return s.tDigestRank, true
	case "tSQueryIndex":
		return s.tSQueryIndex, true
	case "clusterMyShardID":
		return s.clusterMyShardID, true
	case "bitFieldRO":
		return s.bitFieldRO, true
	case "tSAddWithArgs":
		return s.tSAddWithArgs, true
	case "xLen":
		return s.xLen, true
	case "cMSInitByDim":
		return s.cMSInitByDim, true
	case "getBit":
		return s.getBit, true
	case "geoAdd":
		return s.geoAdd, true
	case "xAdd":
		return s.xAdd, true
	case "vEmb":
		return s.vEmb, true
	case "xTrimMinIDApproxMode":
		return s.xTrimMinIDApproxMode, true
	case "pFAdd":
		return s.pFAdd, true
	case "objectEncoding":
		return s.objectEncoding, true
	case "tSCreate":
		return s.tSCreate, true
	case "bZPopMax":
		return s.bZPopMax, true
	case "strLen":
		return s.strLen, true
	case "cFReserveBucketSize":
		return s.cFReserveBucketSize, true
	case "bitOpAndOr":
		return s.bitOpAndOr, true
	case "fTDropIndexWithArgs":
		return s.fTDropIndexWithArgs, true
	case "bFInfoItems":
		return s.bFInfoItems, true
	case "tSMGetWithArgs":
		return s.tSMGetWithArgs, true
	case "newDictBuilder":
		return s.newDictBuilder, true
	case "geoRadius":
		return s.geoRadius, true
	case "renameNX":
		return s.renameNX, true
	case "sRandMemberN":
		return s.sRandMemberN, true
	case "lPos":
		return s.lPos, true
	case "hPExpireWithArgs":
		return s.hPExpireWithArgs, true
	case "geoRadiusStore":
		return s.geoRadiusStore, true
	case "hVals":
		return s.hVals, true
	case "fTDictDump":
		return s.fTDictDump, true
	case "tSInfo":
		return s.tSInfo, true
	case "zScore":
		return s.zScore, true
	case "fTExplain":
		return s.fTExplain, true
	case "clientUnblock":
		return s.clientUnblock, true
	case "shutdownNoSave":
		return s.shutdownNoSave, true
	case "hLen":
		return s.hLen, true
	case "tDigestQuantile":
		return s.tDigestQuantile, true
	case "bFInfoCapacity":
		return s.bFInfoCapacity, true
	case "hSetEXWithArgs":
		return s.hSetEXWithArgs, true
	case "lPop":
		return s.lPop, true
	case "tSMRange":
		return s.tSMRange, true
	case "geoSearch":
		return s.geoSearch, true
	case "pipeline":
		return s.pipeline, true
	case "zRangeByLex":
		return s.zRangeByLex, true
	case "bZMPop":
		return s.bZMPop, true
	case "pFMerge":
		return s.pFMerge, true
	case "lastSave":
		return s.lastSave, true
	case "dBSize":
		return s.dBSize, true
	case "commandList":
		return s.commandList, true
	case "jSONObjLen":
		return s.jSONObjLen, true
	case "geoRadiusByMemberStore":
		return s.geoRadiusByMemberStore, true
	case "xAck":
		return s.xAck, true
	case "xRange":
		return s.xRange, true
	case "tSInfoWithArgs":
		return s.tSInfoWithArgs, true
	case "newExplainBuilder":
		return s.newExplainBuilder, true
	case "cMSMergeWithWeight":
		return s.cMSMergeWithWeight, true
	case "xGroupDelConsumer":
		return s.xGroupDelConsumer, true
	case "sMembers":
		return s.sMembers, true
	case "fTCursorRead":
		return s.fTCursorRead, true
	case "dump":
		return s.dump, true
	case "bFLoadChunk":
		return s.bFLoadChunk, true
	case "bitOpOne":
		return s.bitOpOne, true
	case "aCLDelUser":
		return s.aCLDelUser, true
	case "lSet":
		return s.lSet, true
	case "sDiffStore":
		return s.sDiffStore, true
	case "fCallRo":
		return s.fCallRo, true
	case "clientList":
		return s.clientList, true
	case "tSRange":
		return s.tSRange, true
	case "fTSearch":
		return s.fTSearch, true
	case "hGetAll":
		return s.hGetAll, true
	case "hSetNX":
		return s.hSetNX, true
	case "zAddLT":
		return s.zAddLT, true
	case "clientInfo":
		return s.clientInfo, true
	case "pipelined":
		return s.pipelined, true
	case "lMove":
		return s.lMove, true
	case "xReadGroup":
		return s.xReadGroup, true
	case "fTDropIndex":
		return s.fTDropIndex, true
	case "bFReserveWithArgs":
		return s.bFReserveWithArgs, true
	case "type":
		return s._type, true
	case "clientKillByFilter":
		return s.clientKillByFilter, true
	case "fTCursorDel":
		return s.fTCursorDel, true
	case "fTAggregate":
		return s.fTAggregate, true
	case "newTagValsBuilder":
		return s.newTagValsBuilder, true
	case "zRemRangeByScore":
		return s.zRemRangeByScore, true
	case "cMSInitByProb":
		return s.cMSInitByProb, true
	case "bLMove":
		return s.bLMove, true
	case "clientGetName":
		return s.clientGetName, true
	case "evalRO":
		return s.evalRO, true
	case "fTDictAdd":
		return s.fTDictAdd, true
	case "vDim":
		return s.vDim, true
	case "bFCard":
		return s.bFCard, true
	case "cFLoadChunk":
		return s.cFLoadChunk, true
	case "fTAliasUpdate":
		return s.fTAliasUpdate, true
	case "cFReserveExpansion":
		return s.cFReserveExpansion, true
	case "pSubscribe":
		return s.pSubscribe, true
	case "aCLDryRun":
		return s.aCLDryRun, true
	case "zRevRangeWithScores":
		return s.zRevRangeWithScores, true
	case "touch":
		return s.touch, true
	case "xRevRange":
		return s.xRevRange, true
	case "sMIsMember":
		return s.sMIsMember, true
	case "fTConfigSet":
		return s.fTConfigSet, true
	case "bFInfoFilters":
		return s.bFInfoFilters, true
	case "lIndex":
		return s.lIndex, true
	case "tDigestInfo":
		return s.tDigestInfo, true
	case "bgRewriteAOF":
		return s.bgRewriteAOF, true
	case "sMembersMap":
		return s.sMembersMap, true
	case "xAutoClaimJustID":
		return s.xAutoClaimJustID, true
	case "monitor":
		return s.monitor, true
	case "hPersist":
		return s.hPersist, true
	case "xGroupCreate":
		return s.xGroupCreate, true
	case "slowLogGet":
		return s.slowLogGet, true
	case "echo":
		return s.echo, true
	case "flushAllAsync":
		return s.flushAllAsync, true
	case "unlink":
		return s.unlink, true
	case "configGet":
		return s.configGet, true
	case "sMove":
		return s.sMove, true
	case "scriptLoad":
		return s.scriptLoad, true
	case "setBit":
		return s.setBit, true
	case "readOnly":
		return s.readOnly, true
	case "zDiffStore":
		return s.zDiffStore, true
	case "cFReserveWithArgs":
		return s.cFReserveWithArgs, true
	case "bFInfoExpansion":
		return s.bFInfoExpansion, true
	case "hPExpireAtWithArgs":
		return s.hPExpireAtWithArgs, true
	case "xGroupCreateMkStream":
		return s.xGroupCreateMkStream, true
	case "tSDecrByWithArgs":
		return s.tSDecrByWithArgs, true
	case "geoDist":
		return s.geoDist, true
	case "bFInfoSize":
		return s.bFInfoSize, true
	case "memoryUsage":
		return s.memoryUsage, true
	case "xDelEx":
		return s.xDelEx, true
	case "clusterSaveConfig":
		return s.clusterSaveConfig, true
	case "functionRestore":
		return s.functionRestore, true
	case "vSetAttr":
		return s.vSetAttr, true
	case "decr":
		return s.decr, true
	case "vClearAttributes":
		return s.vClearAttributes, true
	case "bitPosSpan":
		return s.bitPosSpan, true
	case "sScan":
		return s.sScan, true
	}
	return nil, false
}

func (s *ClientClass) GetMethods() []data.Method {
	return []data.Method{
		s.xGroupCreate,
		s.zCard,
		s.close,
		s.hSetEXWithArgs,
		s.save,
		s.fTConfigSet,
		s.xClaim,
		s.bLMPop,
		s.bFScanDump,
		s.tSCreateRuleWithArgs,
		s.hExpireAtWithArgs,
		s.newCursorBuilder,
		s.hStrLen,
		s.vAdd,
		s.sMIsMember,
		s.functionLoad,
		s.setBit,
		s.jSONClear,
		s.clusterInfo,
		s.geoSearch,
		s.topKAdd,
		s.geoRadius,
		s.zIncrBy,
		s.topKIncrBy,
		s.jSONArrLen,
		s.pExpireTime,
		s.del,
		s.lInsertBefore,
		s.vCard,
		s.echo,
		s.tSIncrByWithArgs,
		s.clusterDelSlotsRange,
		s.cMSMerge,
		s.hSetNX,
		s.fTConfigGet,
		s.setEx,
		s.bLPop,
		s.shutdownNoSave,
		s.zRandMember,
		s.zAdd,
		s.cFCount,
		s.hRandField,
		s.hExpire,
		s.hSet,
		s.bitCount,
		s.pFMerge,
		s.bitOpXor,
		s.bitOpOr,
		s.xClaimJustID,
		s.mGet,
		s.hGet,
		s.tDigestCreateWithCompression,
		s.clusterGetKeysInSlot,
		s.bFLoadChunk,
		s.xDelEx,
		s.incrByFloat,
		s.fTAliasUpdate,
		s.withTimeout,
		s.zDiffStore,
		s.bitPosSpan,
		s.bFInfoExpansion,
		s.hExpireWithArgs,
		s.flushDBAsync,
		s.cFReserveMaxIterations,
		s.vLinksWithScores,
		s.bZPopMin,
		s.zRemRangeByRank,
		s.rPush,
		s.zRemRangeByScore,
		s.keys,
		s.bFInfoArg,
		s.rPushX,
		s.topKQuery,
		s.hPExpireWithArgs,
		s.vSetAttr,
		s.vRem,
		s.tSIncrBy,
		s.cFReserve,
		s.xReadStreams,
		s.scanType,
		s.jSONArrPop,
		s.cFLoadChunk,
		s.functionList,
		s.pubSubNumPat,
		s.zInterStore,
		s.aCLLogReset,
		s.aCLDelUser,
		s.sInter,
		s.hPExpire,
		s.rPopLPush,
		s.fTSearch,
		s.xGroupDelConsumer,
		s.vInfo,
		s.zUnion,
		s.jSONMSet,
		s.jSONMerge,
		s.jSONStrAppend,
		s.newSearchInfoBuilder,
		s.fTExplain,
		s.vAddWithArgs,
		s.clientUnblock,
		s.quit,
		s.copy,
		s.publish,
		s.zRank,
		s.sPopN,
		s.tSCreateRule,
		s.newSynUpdateBuilder,
		s.conn,
		s.fTSpellCheck,
		s.geoDist,
		s.bFReserveNonScaling,
		s.subscribe,
		s.rPopCount,
		s.slowLogGet,
		s.xTrimMinIDMode,
		s.configResetStat,
		s.jSONType,
		s.zRangeStore,
		s.jSONObjKeys,
		s.vSimWithScores,
		s.bRPop,
		s.hExpireAt,
		s.zRandMemberWithScores,
		s.getRange,
		s.fCallRo,
		s.clusterMyID,
		s.sDiffStore,
		s.zRevRangeWithScores,
		s.clusterCountKeysInSlot,
		s.setXX,
		s.lastSave,
		s.clientUnblockWithError,
		s.tSDeleteRule,
		s.lRem,
		s.tDigestReset,
		s.configRewrite,
		s.clusterMyShardID,
		s.tSDel,
		s.pubSubChannels,
		s.fTExplainWithArgs,
		s.geoRadiusStore,
		s.persist,
		s.xDel,
		s.hExists,
		s.bFMAdd,
		s.aCLCat,
		s.pipelined,
		s.vRandMemberCount,
		s.fTDictAdd,
		s.hGetEX,
		s.tSRevRange,
		s.tSAlter,
		s.newTagValsBuilder,
		s.string,
		s.fTSearchWithArgs,
		s.clusterAddSlots,
		s.hGetEXWithArgs,
		s.evalSha,
		s.jSONObjLen,
		s.sUnionStore,
		s.wait,
		s.sScan,
		s.strLen,
		s.clientList,
		s.cMSIncrBy,
		s.tSRange,
		s.memoryUsage,
		s.topKCount,
		s.geoHash,
		s.xAutoClaim,
		s.xPending,
		s.jSONMSetArgs,
		s.incr,
		s.lPushX,
		s.fTAlter,
		s.lRange,
		s.getDel,
		s.sMembersMap,
		s.process,
		s.newAliasBuilder,
		s.zAddGT,
		s.bFAdd,
		s.append,
		s.sAdd,
		s.bitOpAnd,
		s.zCount,
		s.zPopMax,
		s.fT_List,
		s.functionFlush,
		s.zRevRange,
		s.zAddNX,
		s.zRemRangeByLex,
		s.flushAll,
		s.do,
		s.options,
		s.jSONSet,
		s.zLexCount,
		s.hPTTL,
		s.bFCard,
		s.xGroupSetID,
		s.pubSubNumSub,
		s.functionFlushAsync,
		s.hGetAll,
		s.tSRangeWithArgs,
		s.topKListWithCount,
		s.watch,
		s.scriptLoad,
		s.fTAliasDel,
		s.cFScanDump,
		s.zInterCard,
		s.hKeys,
		s.tSAddWithArgs,
		s.lPopCount,
		s.bitOpOne,
		s.bitFieldRO,
		s.newSpellCheckBuilder,
		s.flushDB,
		s.zScore,
		s.bFReserveExpansion,
		s.clientInfo,
		s.xTrimMinID,
		s.objectIdleTime,
		s.tDigestCDF,
		s.zRevRankWithScore,
		s.functionLoadReplace,
		s.cMSMergeWithWeight,
		s.tSMAdd,
		s.xGroupCreateMkStream,
		s.hExpireTime,
		s.geoSearchStore,
		s.jSONDebugMemory,
		s.txPipeline,
		s.infoMap,
		s.incrBy,
		s.readWrite,
		s.expireLT,
		s.zRankWithScore,
		s.fTExplainCli,
		s.xTrimMaxLenMode,
		s.clusterDelSlots,
		s.debugObject,
		s.bFInsert,
		s.hIncrByFloat,
		s.tDigestByRevRank,
		s.fTInfo,
		s.clientKillByFilter,
		s.aCLList,
		s.fTCreate,
		s.lPop,
		s.bitOpNot,
		s.tSMGetWithArgs,
		s.rename,
		s.hScanNoValues,
		s.clientKill,
		s.sortInterfaces,
		s.hSetEX,
		s.hGetDel,
		s.tSMGet,
		s.clusterSlots,
		s.setArgs,
		s.hPExpireAt,
		s.command,
		s.scan,
		s.zRevRangeByScoreWithScores,
		s.xTrimMaxLen,
		s.commandGetKeys,
		s.lPush,
		s.commandList,
		s.xInfoConsumers,
		s.newSearchBuilder,
		s.pSubscribe,
		s.clusterKeySlot,
		s.zAddXX,
		s.sPublish,
		s.tDigestRevRank,
		s.bFInfoItems,
		s.vClearAttributes,
		s.mSetNX,
		s.cFInsert,
		s.zAddLT,
		s.tTL,
		s.clusterResetSoft,
		s.zPopMin,
		s.bFInfoCapacity,
		s.bZMPop,
		s.sortRO,
		s.shutdown,
		s.exists,
		s.tSMRange,
		s.clusterResetHard,
		s.cFExists,
		s._type,
		s.bFMExists,
		s.clusterAddSlotsRange,
		s.clusterSaveConfig,
		s.xRangeN,
		s.tSCreate,
		s.vSimWithArgs,
		s.cMSInfo,
		s.evalShaRO,
		s.set,
		s.jSONGet,
		s.topKInfo,
		s.hPExpireAtWithArgs,
		s.aCLSetUser,
		s.hPersist,
		s.zRange,
		s.zRangeByScore,
		s.bFInfo,
		s.xInfoGroups,
		s.addHook,
		s.decrBy,
		s.bFReserve,
		s.xRevRange,
		s.sSubscribe,
		s.lMPop,
		s.pTTL,
		s.zDiffWithScores,
		s.zMPop,
		s.newCreateIndexBuilder,
		s.sInterStore,
		s.bgSave,
		s.xAck,
		s.sortStore,
		s.pExpireAt,
		s.hIncrBy,
		s.jSONArrIndexWithArgs,
		s.tSMRevRange,
		s.clientUnpause,
		s.scriptFlush,
		s.vRandMember,
		s.unlink,
		s.scriptExists,
		s.dBSize,
		s.fTSynUpdate,
		s.flushAllAsync,
		s.migrate,
		s.clusterForget,
		s.sMove,
		s.eval,
		s.zAddArgsIncr,
		s.tDigestRank,
		s.geoAdd,
		s.mSet,
		s.pExpire,
		s.clusterShards,
		s.commandGetKeysAndFlags,
		s.expireXX,
		s.xAutoClaimJustID,
		s.cMSInitByDim,
		s.clusterMeet,
		s.jSONGetWithArgs,
		s.tSGetWithArgs,
		s.functionRestore,
		s.clusterLinks,
		s.setNX,
		s.evalRO,
		s.jSONArrIndex,
		s.clientID,
		s.txPipelined,
		s.sIsMember,
		s.lLen,
		s.moduleLoadex,
		s.hPExpireTime,
		s.cFReserveBucketSize,
		s.sInterCard,
		s.tSDecrBy,
		s.expireAt,
		s.move,
		s.tSInfoWithArgs,
		s.xGroupCreateConsumer,
		s.sUnion,
		s.sDiff,
		s.tSRevRangeWithArgs,
		s.zInter,
		s.tDigestCreate,
		s.jSONArrTrim,
		s.monitor,
		s.sync,
		s.setRange,
		s.zRangeWithScores,
		s.pFAdd,
		s.bRPopLPush,
		s.newAggregateBuilder,
		s.tSQueryIndex,
		s.objectRefCount,
		s.scriptKill,
		s.topKReserve,
		s.expireTime,
		s.bgRewriteAOF,
		s.functionKill,
		s.hMGet,
		s.zRevRangeByLex,
		s.restoreReplace,
		s.bZPopMax,
		s.tDigestMin,
		s.tSMRevRangeWithArgs,
		s.cFAddNX,
		s.fTCursorDel,
		s.clusterFailover,
		s.bFReserveWithArgs,
		s.hLen,
		s.fTSynUpdateWithArgs,
		s.hScan,
		s.vSim,
		s.jSONArrTrimWithArgs,
		s.fTAliasAdd,
		s.xPendingExt,
		s.lIndex,
		s.tDigestQuantile,
		s.bitOpAndOr,
		s.tDigestMax,
		s.cFMExists,
		s.getSet,
		s.lPos,
		s.lSet,
		s.ping,
		s.bitField,
		s.xTrimMaxLenApproxMode,
		s.zRangeByLex,
		s.expire,
		s.bitOpDiff,
		s.clusterSlaves,
		s.objectFreq,
		s.cFInfo,
		s.decr,
		s.jSONArrInsert,
		s.tDigestTrimmedMean,
		s.expireGT,
		s.xInfoStreamFull,
		s.xLen,
		s.hRandFieldWithValues,
		s.zRevRangeByScore,
		s.poolStats,
		s.tSAdd,
		s.sRandMember,
		s.fTSynDump,
		s.jSONMGet,
		s.zRangeArgsWithScores,
		s.restore,
		s.vGetAttr,
		s.sRem,
		s.lMove,
		s.hMSet,
		s.newDictBuilder,
		s.tDigestInfo,
		s.readOnly,
		s.tSCreateWithArgs,
		s.geoRadiusByMemberStore,
		s.jSONToggle,
		s.touch,
		s.clusterReplicate,
		s.pipeline,
		s.get,
		s.xGroupDestroy,
		s.xReadGroup,
		s.lInsert,
		s.tDigestAdd,
		s.hTTL,
		s.lCS,
		s.hVals,
		s.zInterWithScores,
		s.waitAOF,
		s.functionStats,
		s.xRead,
		s.clusterCountFailureReports,
		s.slaveOf,
		s.jSONSetMode,
		s.tDigestByRank,
		s.topKList,
		s.xTrimMinIDApproxMode,
		s.jSONArrAppend,
		s.jSONNumIncrBy,
		s.tSGet,
		s.vDim,
		s.zMScore,
		s.sCard,
		s.fTDictDump,
		s.zRangeArgs,
		s.cFDel,
		s.xRevRangeN,
		s.aCLLog,
		s.xRange,
		s.configSet,
		s.objectEncoding,
		s.info,
		s.cFReserveExpansion,
		s.cMSInitByProb,
		s.configGet,
		s.hDel,
		s.clusterNodes,
		s.zRem,
		s.fTDropIndex,
		s.xAckDel,
		s.topKReserveWithOptions,
		s.geoSearchLocation,
		s.bitOpDiff1,
		s.dump,
		s.lInsertAfter,
		s.tDigestMerge,
		s.tSInfo,
		s.getBit,
		s.zUnionWithScores,
		s.xInfoStream,
		s.zUnionStore,
		s.vLinks,
		s.fTSpellCheckWithArgs,
		s.geoPos,
		s.newDropIndexBuilder,
		s.cMSQuery,
		s.zRevRank,
		s.newExplainBuilder,
		s.jSONDel,
		s.zAddArgs,
		s.fCall,
		s.rPop,
		s.cFReserveWithArgs,
		s.fTAggregateWithArgs,
		s.clientGetName,
		s.randomKey,
		s.jSONStrLen,
		s.cFInsertNX,
		s.sort,
		s.aCLCatArgs,
		s.fTDictDel,
		s.fTAggregate,
		s.xTrimMinIDApprox,
		s.jSONForget,
		s.fTCursorRead,
		s.getEx,
		s.fTTagVals,
		s.lPosCount,
		s.vEmb,
		s.functionDump,
		s.bFInfoFilters,
		s.sRandMemberN,
		s.bFExists,
		s.sMembers,
		s.tSMRangeWithArgs,
		s.shutdownSave,
		s.pubSubShardChannels,
		s.zDiff,
		s.functionDelete,
		s.pubSubShardNumSub,
		s.zRangeByScoreWithScores,
		s.pFCount,
		s.fTDropIndexWithArgs,
		s.xTrimMaxLenApprox,
		s.time,
		s.cFAdd,
		s.lTrim,
		s.tSDecrByWithArgs,
		s.expireNX,
		s.xAdd,
		s.bLMove,
		s.geoRadiusByMember,
		s.renameNX,
		s.aCLDryRun,
		s.sPop,
		s.zScan,
		s.bitPos,
		s.bFInfoSize,
		s.clientPause,
		s.vSimWithArgsWithScores,
	}
}

func (s *ClientClass) GetConstruct() data.Method { return nil }

func (s *ClientClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *ClientClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *ClientClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}

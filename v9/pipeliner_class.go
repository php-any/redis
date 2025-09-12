package v9

import (
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewPipelinerClass() data.ClassStmt {
	return &PipelinerClass{
		source:                       nil,
		rPush:                        &PipelinerRPushMethod{source: nil},
		clusterDelSlots:              &PipelinerClusterDelSlotsMethod{source: nil},
		topKListWithCount:            &PipelinerTopKListWithCountMethod{source: nil},
		configGet:                    &PipelinerConfigGetMethod{source: nil},
		clusterFailover:              &PipelinerClusterFailoverMethod{source: nil},
		xGroupDestroy:                &PipelinerXGroupDestroyMethod{source: nil},
		randomKey:                    &PipelinerRandomKeyMethod{source: nil},
		tDigestReset:                 &PipelinerTDigestResetMethod{source: nil},
		cFReserve:                    &PipelinerCFReserveMethod{source: nil},
		clusterKeySlot:               &PipelinerClusterKeySlotMethod{source: nil},
		unlink:                       &PipelinerUnlinkMethod{source: nil},
		sRandMember:                  &PipelinerSRandMemberMethod{source: nil},
		sPop:                         &PipelinerSPopMethod{source: nil},
		zRangeByScore:                &PipelinerZRangeByScoreMethod{source: nil},
		bFLoadChunk:                  &PipelinerBFLoadChunkMethod{source: nil},
		topKReserveWithOptions:       &PipelinerTopKReserveWithOptionsMethod{source: nil},
		memoryUsage:                  &PipelinerMemoryUsageMethod{source: nil},
		mSetNX:                       &PipelinerMSetNXMethod{source: nil},
		cFScanDump:                   &PipelinerCFScanDumpMethod{source: nil},
		tSDel:                        &PipelinerTSDelMethod{source: nil},
		clientList:                   &PipelinerClientListMethod{source: nil},
		bFInfoSize:                   &PipelinerBFInfoSizeMethod{source: nil},
		cFLoadChunk:                  &PipelinerCFLoadChunkMethod{source: nil},
		vCard:                        &PipelinerVCardMethod{source: nil},
		vSim:                         &PipelinerVSimMethod{source: nil},
		tSInfo:                       &PipelinerTSInfoMethod{source: nil},
		tSMRevRangeWithArgs:          &PipelinerTSMRevRangeWithArgsMethod{source: nil},
		pipelined:                    &PipelinerPipelinedMethod{source: nil},
		xDelEx:                       &PipelinerXDelExMethod{source: nil},
		fTDictDel:                    &PipelinerFTDictDelMethod{source: nil},
		cMSInfo:                      &PipelinerCMSInfoMethod{source: nil},
		zCount:                       &PipelinerZCountMethod{source: nil},
		sortRO:                       &PipelinerSortROMethod{source: nil},
		len:                          &PipelinerLenMethod{source: nil},
		cFCount:                      &PipelinerCFCountMethod{source: nil},
		bFReserve:                    &PipelinerBFReserveMethod{source: nil},
		shutdown:                     &PipelinerShutdownMethod{source: nil},
		hStrLen:                      &PipelinerHStrLenMethod{source: nil},
		zRevRank:                     &PipelinerZRevRankMethod{source: nil},
		fTSpellCheck:                 &PipelinerFTSpellCheckMethod{source: nil},
		zRandMember:                  &PipelinerZRandMemberMethod{source: nil},
		aCLLogReset:                  &PipelinerACLLogResetMethod{source: nil},
		fTSynDump:                    &PipelinerFTSynDumpMethod{source: nil},
		clientInfo:                   &PipelinerClientInfoMethod{source: nil},
		cFAdd:                        &PipelinerCFAddMethod{source: nil},
		xGroupCreateConsumer:         &PipelinerXGroupCreateConsumerMethod{source: nil},
		zRange:                       &PipelinerZRangeMethod{source: nil},
		tDigestByRank:                &PipelinerTDigestByRankMethod{source: nil},
		zScan:                        &PipelinerZScanMethod{source: nil},
		flushAll:                     &PipelinerFlushAllMethod{source: nil},
		setEx:                        &PipelinerSetExMethod{source: nil},
		evalRO:                       &PipelinerEvalROMethod{source: nil},
		bFInfoCapacity:               &PipelinerBFInfoCapacityMethod{source: nil},
		cMSIncrBy:                    &PipelinerCMSIncrByMethod{source: nil},
		swapDB:                       &PipelinerSwapDBMethod{source: nil},
		tSDeleteRule:                 &PipelinerTSDeleteRuleMethod{source: nil},
		xTrimMaxLenApproxMode:        &PipelinerXTrimMaxLenApproxModeMethod{source: nil},
		sPopN:                        &PipelinerSPopNMethod{source: nil},
		readWrite:                    &PipelinerReadWriteMethod{source: nil},
		pubSubShardChannels:          &PipelinerPubSubShardChannelsMethod{source: nil},
		getEx:                        &PipelinerGetExMethod{source: nil},
		tDigestInfo:                  &PipelinerTDigestInfoMethod{source: nil},
		xLen:                         &PipelinerXLenMethod{source: nil},
		del:                          &PipelinerDelMethod{source: nil},
		cMSQuery:                     &PipelinerCMSQueryMethod{source: nil},
		zRemRangeByRank:              &PipelinerZRemRangeByRankMethod{source: nil},
		commandGetKeysAndFlags:       &PipelinerCommandGetKeysAndFlagsMethod{source: nil},
		hSetEX:                       &PipelinerHSetEXMethod{source: nil},
		clusterReplicate:             &PipelinerClusterReplicateMethod{source: nil},
		zRangeByLex:                  &PipelinerZRangeByLexMethod{source: nil},
		xInfoStream:                  &PipelinerXInfoStreamMethod{source: nil},
		fTDropIndexWithArgs:          &PipelinerFTDropIndexWithArgsMethod{source: nil},
		echo:                         &PipelinerEchoMethod{source: nil},
		topKCount:                    &PipelinerTopKCountMethod{source: nil},
		sCard:                        &PipelinerSCardMethod{source: nil},
		expireNX:                     &PipelinerExpireNXMethod{source: nil},
		lRange:                       &PipelinerLRangeMethod{source: nil},
		fTAlter:                      &PipelinerFTAlterMethod{source: nil},
		exists:                       &PipelinerExistsMethod{source: nil},
		strLen:                       &PipelinerStrLenMethod{source: nil},
		xClaim:                       &PipelinerXClaimMethod{source: nil},
		xAutoClaimJustID:             &PipelinerXAutoClaimJustIDMethod{source: nil},
		zAddArgs:                     &PipelinerZAddArgsMethod{source: nil},
		fTAggregateWithArgs:          &PipelinerFTAggregateWithArgsMethod{source: nil},
		cFReserveBucketSize:          &PipelinerCFReserveBucketSizeMethod{source: nil},
		geoSearch:                    &PipelinerGeoSearchMethod{source: nil},
		tSRevRangeWithArgs:           &PipelinerTSRevRangeWithArgsMethod{source: nil},
		zRemRangeByScore:             &PipelinerZRemRangeByScoreMethod{source: nil},
		sRem:                         &PipelinerSRemMethod{source: nil},
		hMGet:                        &PipelinerHMGetMethod{source: nil},
		commandGetKeys:               &PipelinerCommandGetKeysMethod{source: nil},
		vAddWithArgs:                 &PipelinerVAddWithArgsMethod{source: nil},
		aCLList:                      &PipelinerACLListMethod{source: nil},
		configRewrite:                &PipelinerConfigRewriteMethod{source: nil},
		jSONGetWithArgs:              &PipelinerJSONGetWithArgsMethod{source: nil},
		do:                           &PipelinerDoMethod{source: nil},
		clusterNodes:                 &PipelinerClusterNodesMethod{source: nil},
		hExpireAtWithArgs:            &PipelinerHExpireAtWithArgsMethod{source: nil},
		topKAdd:                      &PipelinerTopKAddMethod{source: nil},
		tSDecrByWithArgs:             &PipelinerTSDecrByWithArgsMethod{source: nil},
		tDigestRevRank:               &PipelinerTDigestRevRankMethod{source: nil},
		cMSInitByProb:                &PipelinerCMSInitByProbMethod{source: nil},
		keys:                         &PipelinerKeysMethod{source: nil},
		functionFlush:                &PipelinerFunctionFlushMethod{source: nil},
		getRange:                     &PipelinerGetRangeMethod{source: nil},
		tSAddWithArgs:                &PipelinerTSAddWithArgsMethod{source: nil},
		geoRadiusByMember:            &PipelinerGeoRadiusByMemberMethod{source: nil},
		flushDB:                      &PipelinerFlushDBMethod{source: nil},
		bFInfoFilters:                &PipelinerBFInfoFiltersMethod{source: nil},
		clusterSlots:                 &PipelinerClusterSlotsMethod{source: nil},
		tTL:                          &PipelinerTTLMethod{source: nil},
		geoRadius:                    &PipelinerGeoRadiusMethod{source: nil},
		fTCursorDel:                  &PipelinerFTCursorDelMethod{source: nil},
		bFAdd:                        &PipelinerBFAddMethod{source: nil},
		bRPop:                        &PipelinerBRPopMethod{source: nil},
		sAdd:                         &PipelinerSAddMethod{source: nil},
		scriptLoad:                   &PipelinerScriptLoadMethod{source: nil},
		vRem:                         &PipelinerVRemMethod{source: nil},
		bitOpDiff1:                   &PipelinerBitOpDiff1Method{source: nil},
		bFInfoExpansion:              &PipelinerBFInfoExpansionMethod{source: nil},
		xGroupCreate:                 &PipelinerXGroupCreateMethod{source: nil},
		tSMAdd:                       &PipelinerTSMAddMethod{source: nil},
		bLMPop:                       &PipelinerBLMPopMethod{source: nil},
		lPopCount:                    &PipelinerLPopCountMethod{source: nil},
		cFInsertNX:                   &PipelinerCFInsertNXMethod{source: nil},
		_type:                        &PipelinerTypeMethod{source: nil},
		jSONMSet:                     &PipelinerJSONMSetMethod{source: nil},
		sUnionStore:                  &PipelinerSUnionStoreMethod{source: nil},
		xAck:                         &PipelinerXAckMethod{source: nil},
		fTAliasUpdate:                &PipelinerFTAliasUpdateMethod{source: nil},
		clientSetName:                &PipelinerClientSetNameMethod{source: nil},
		dump:                         &PipelinerDumpMethod{source: nil},
		restore:                      &PipelinerRestoreMethod{source: nil},
		clusterCountKeysInSlot:       &PipelinerClusterCountKeysInSlotMethod{source: nil},
		pipeline:                     &PipelinerPipelineMethod{source: nil},
		zRevRange:                    &PipelinerZRevRangeMethod{source: nil},
		zRangeArgs:                   &PipelinerZRangeArgsMethod{source: nil},
		scriptFlush:                  &PipelinerScriptFlushMethod{source: nil},
		vSimWithScores:               &PipelinerVSimWithScoresMethod{source: nil},
		pubSubShardNumSub:            &PipelinerPubSubShardNumSubMethod{source: nil},
		pubSubChannels:               &PipelinerPubSubChannelsMethod{source: nil},
		tSGetWithArgs:                &PipelinerTSGetWithArgsMethod{source: nil},
		sInterCard:                   &PipelinerSInterCardMethod{source: nil},
		zInterWithScores:             &PipelinerZInterWithScoresMethod{source: nil},
		functionRestore:              &PipelinerFunctionRestoreMethod{source: nil},
		zRemRangeByLex:               &PipelinerZRemRangeByLexMethod{source: nil},
		fTSearch:                     &PipelinerFTSearchMethod{source: nil},
		bFReserveNonScaling:          &PipelinerBFReserveNonScalingMethod{source: nil},
		sUnion:                       &PipelinerSUnionMethod{source: nil},
		sortInterfaces:               &PipelinerSortInterfacesMethod{source: nil},
		topKIncrBy:                   &PipelinerTopKIncrByMethod{source: nil},
		pExpireTime:                  &PipelinerPExpireTimeMethod{source: nil},
		sInterStore:                  &PipelinerSInterStoreMethod{source: nil},
		clusterAddSlots:              &PipelinerClusterAddSlotsMethod{source: nil},
		bitOpOr:                      &PipelinerBitOpOrMethod{source: nil},
		renameNX:                     &PipelinerRenameNXMethod{source: nil},
		command:                      &PipelinerCommandMethod{source: nil},
		_select:                      &PipelinerSelectMethod{source: nil},
		jSONMGet:                     &PipelinerJSONMGetMethod{source: nil},
		xPendingExt:                  &PipelinerXPendingExtMethod{source: nil},
		setArgs:                      &PipelinerSetArgsMethod{source: nil},
		incrByFloat:                  &PipelinerIncrByFloatMethod{source: nil},
		quit:                         &PipelinerQuitMethod{source: nil},
		clusterSlaves:                &PipelinerClusterSlavesMethod{source: nil},
		zAdd:                         &PipelinerZAddMethod{source: nil},
		bitFieldRO:                   &PipelinerBitFieldROMethod{source: nil},
		tSMGetWithArgs:               &PipelinerTSMGetWithArgsMethod{source: nil},
		expireTime:                   &PipelinerExpireTimeMethod{source: nil},
		fTCursorRead:                 &PipelinerFTCursorReadMethod{source: nil},
		incrBy:                       &PipelinerIncrByMethod{source: nil},
		lPos:                         &PipelinerLPosMethod{source: nil},
		getBit:                       &PipelinerGetBitMethod{source: nil},
		evalShaRO:                    &PipelinerEvalShaROMethod{source: nil},
		clientUnpause:                &PipelinerClientUnpauseMethod{source: nil},
		cMSInitByDim:                 &PipelinerCMSInitByDimMethod{source: nil},
		fTCreate:                     &PipelinerFTCreateMethod{source: nil},
		getSet:                       &PipelinerGetSetMethod{source: nil},
		rPopLPush:                    &PipelinerRPopLPushMethod{source: nil},
		expire:                       &PipelinerExpireMethod{source: nil},
		txPipelined:                  &PipelinerTxPipelinedMethod{source: nil},
		hExpireAt:                    &PipelinerHExpireAtMethod{source: nil},
		clientID:                     &PipelinerClientIDMethod{source: nil},
		jSONMSetArgs:                 &PipelinerJSONMSetArgsMethod{source: nil},
		scanType:                     &PipelinerScanTypeMethod{source: nil},
		functionStats:                &PipelinerFunctionStatsMethod{source: nil},
		rPushX:                       &PipelinerRPushXMethod{source: nil},
		geoHash:                      &PipelinerGeoHashMethod{source: nil},
		flushDBAsync:                 &PipelinerFlushDBAsyncMethod{source: nil},
		jSONArrTrim:                  &PipelinerJSONArrTrimMethod{source: nil},
		zRevRangeByLex:               &PipelinerZRevRangeByLexMethod{source: nil},
		slowLogGet:                   &PipelinerSlowLogGetMethod{source: nil},
		bRPopLPush:                   &PipelinerBRPopLPushMethod{source: nil},
		lMPop:                        &PipelinerLMPopMethod{source: nil},
		jSONForget:                   &PipelinerJSONForgetMethod{source: nil},
		expireLT:                     &PipelinerExpireLTMethod{source: nil},
		xTrimMinIDMode:               &PipelinerXTrimMinIDModeMethod{source: nil},
		zDiff:                        &PipelinerZDiffMethod{source: nil},
		clientGetName:                &PipelinerClientGetNameMethod{source: nil},
		hSetEXWithArgs:               &PipelinerHSetEXWithArgsMethod{source: nil},
		aCLSetUser:                   &PipelinerACLSetUserMethod{source: nil},
		tSDecrBy:                     &PipelinerTSDecrByMethod{source: nil},
		setRange:                     &PipelinerSetRangeMethod{source: nil},
		tDigestCreateWithCompression: &PipelinerTDigestCreateWithCompressionMethod{source: nil},
		fTDropIndex:                  &PipelinerFTDropIndexMethod{source: nil},
		lInsertBefore:                &PipelinerLInsertBeforeMethod{source: nil},
		save:                         &PipelinerSaveMethod{source: nil},
		lastSave:                     &PipelinerLastSaveMethod{source: nil},
		hDel:                         &PipelinerHDelMethod{source: nil},
		moduleLoadex:                 &PipelinerModuleLoadexMethod{source: nil},
		cMSMerge:                     &PipelinerCMSMergeMethod{source: nil},
		fTInfo:                       &PipelinerFTInfoMethod{source: nil},
		clientPause:                  &PipelinerClientPauseMethod{source: nil},
		bitPosSpan:                   &PipelinerBitPosSpanMethod{source: nil},
		zRem:                         &PipelinerZRemMethod{source: nil},
		pubSubNumPat:                 &PipelinerPubSubNumPatMethod{source: nil},
		fCallRo:                      &PipelinerFCallRoMethod{source: nil},
		jSONMerge:                    &PipelinerJSONMergeMethod{source: nil},
		hScan:                        &PipelinerHScanMethod{source: nil},
		clusterMeet:                  &PipelinerClusterMeetMethod{source: nil},
		tSIncrBy:                     &PipelinerTSIncrByMethod{source: nil},
		get:                          &PipelinerGetMethod{source: nil},
		fTDictAdd:                    &PipelinerFTDictAddMethod{source: nil},
		mSet:                         &PipelinerMSetMethod{source: nil},
		vInfo:                        &PipelinerVInfoMethod{source: nil},
		zAddGT:                       &PipelinerZAddGTMethod{source: nil},
		functionFlushAsync:           &PipelinerFunctionFlushAsyncMethod{source: nil},
		touch:                        &PipelinerTouchMethod{source: nil},
		txPipeline:                   &PipelinerTxPipelineMethod{source: nil},
		bitOpAnd:                     &PipelinerBitOpAndMethod{source: nil},
		jSONType:                     &PipelinerJSONTypeMethod{source: nil},
		lMove:                        &PipelinerLMoveMethod{source: nil},
		aCLLog:                       &PipelinerACLLogMethod{source: nil},
		bitField:                     &PipelinerBitFieldMethod{source: nil},
		jSONNumIncrBy:                &PipelinerJSONNumIncrByMethod{source: nil},
		aCLCatArgs:                   &PipelinerACLCatArgsMethod{source: nil},
		geoRadiusStore:               &PipelinerGeoRadiusStoreMethod{source: nil},
		jSONArrIndex:                 &PipelinerJSONArrIndexMethod{source: nil},
		lPushX:                       &PipelinerLPushXMethod{source: nil},
		zCard:                        &PipelinerZCardMethod{source: nil},
		tSCreateWithArgs:             &PipelinerTSCreateWithArgsMethod{source: nil},
		fTSearchWithArgs:             &PipelinerFTSearchWithArgsMethod{source: nil},
		zPopMax:                      &PipelinerZPopMaxMethod{source: nil},
		objectIdleTime:               &PipelinerObjectIdleTimeMethod{source: nil},
		tSIncrByWithArgs:             &PipelinerTSIncrByWithArgsMethod{source: nil},
		sRandMemberN:                 &PipelinerSRandMemberNMethod{source: nil},
		clientKill:                   &PipelinerClientKillMethod{source: nil},
		objectEncoding:               &PipelinerObjectEncodingMethod{source: nil},
		bitCount:                     &PipelinerBitCountMethod{source: nil},
		zRank:                        &PipelinerZRankMethod{source: nil},
		bitOpXor:                     &PipelinerBitOpXorMethod{source: nil},
		vDim:                         &PipelinerVDimMethod{source: nil},
		setXX:                        &PipelinerSetXXMethod{source: nil},
		hPersist:                     &PipelinerHPersistMethod{source: nil},
		functionLoad:                 &PipelinerFunctionLoadMethod{source: nil},
		xReadGroup:                   &PipelinerXReadGroupMethod{source: nil},
		bZPopMax:                     &PipelinerBZPopMaxMethod{source: nil},
		clusterForget:                &PipelinerClusterForgetMethod{source: nil},
		clusterAddSlotsRange:         &PipelinerClusterAddSlotsRangeMethod{source: nil},
		xTrimMaxLenApprox:            &PipelinerXTrimMaxLenApproxMethod{source: nil},
		bitOpAndOr:                   &PipelinerBitOpAndOrMethod{source: nil},
		zRankWithScore:               &PipelinerZRankWithScoreMethod{source: nil},
		jSONArrIndexWithArgs:         &PipelinerJSONArrIndexWithArgsMethod{source: nil},
		bFReserveWithArgs:            &PipelinerBFReserveWithArgsMethod{source: nil},
		decr:                         &PipelinerDecrMethod{source: nil},
		hPExpireAt:                   &PipelinerHPExpireAtMethod{source: nil},
		migrate:                      &PipelinerMigrateMethod{source: nil},
		hRandField:                   &PipelinerHRandFieldMethod{source: nil},
		tDigestCDF:                   &PipelinerTDigestCDFMethod{source: nil},
		jSONToggle:                   &PipelinerJSONToggleMethod{source: nil},
		cFInfo:                       &PipelinerCFInfoMethod{source: nil},
		bFInfo:                       &PipelinerBFInfoMethod{source: nil},
		bitOpNot:                     &PipelinerBitOpNotMethod{source: nil},
		hPExpire:                     &PipelinerHPExpireMethod{source: nil},
		zRangeByScoreWithScores:      &PipelinerZRangeByScoreWithScoresMethod{source: nil},
		shutdownNoSave:               &PipelinerShutdownNoSaveMethod{source: nil},
		topKList:                     &PipelinerTopKListMethod{source: nil},
		append:                       &PipelinerAppendMethod{source: nil},
		hScanNoValues:                &PipelinerHScanNoValuesMethod{source: nil},
		scan:                         &PipelinerScanMethod{source: nil},
		cFAddNX:                      &PipelinerCFAddNXMethod{source: nil},
		aCLCat:                       &PipelinerACLCatMethod{source: nil},
		vSimWithArgs:                 &PipelinerVSimWithArgsMethod{source: nil},
		bFInfoArg:                    &PipelinerBFInfoArgMethod{source: nil},
		jSONSetMode:                  &PipelinerJSONSetModeMethod{source: nil},
		objectRefCount:               &PipelinerObjectRefCountMethod{source: nil},
		hGetEXWithArgs:               &PipelinerHGetEXWithArgsMethod{source: nil},
		hGetDel:                      &PipelinerHGetDelMethod{source: nil},
		sDiff:                        &PipelinerSDiffMethod{source: nil},
		lCS:                          &PipelinerLCSMethod{source: nil},
		bFInsert:                     &PipelinerBFInsertMethod{source: nil},
		pubSubNumSub:                 &PipelinerPubSubNumSubMethod{source: nil},
		hVals:                        &PipelinerHValsMethod{source: nil},
		functionLoadReplace:          &PipelinerFunctionLoadReplaceMethod{source: nil},
		vRandMember:                  &PipelinerVRandMemberMethod{source: nil},
		fTExplain:                    &PipelinerFTExplainMethod{source: nil},
		sMembersMap:                  &PipelinerSMembersMapMethod{source: nil},
		configResetStat:              &PipelinerConfigResetStatMethod{source: nil},
		persist:                      &PipelinerPersistMethod{source: nil},
		readOnly:                     &PipelinerReadOnlyMethod{source: nil},
		xRevRangeN:                   &PipelinerXRevRangeNMethod{source: nil},
		bFInfoItems:                  &PipelinerBFInfoItemsMethod{source: nil},
		fTExplainWithArgs:            &PipelinerFTExplainWithArgsMethod{source: nil},
		sMembers:                     &PipelinerSMembersMethod{source: nil},
		bLPop:                        &PipelinerBLPopMethod{source: nil},
		jSONSet:                      &PipelinerJSONSetMethod{source: nil},
		fTSynUpdateWithArgs:          &PipelinerFTSynUpdateWithArgsMethod{source: nil},
		hIncrBy:                      &PipelinerHIncrByMethod{source: nil},
		hMSet:                        &PipelinerHMSetMethod{source: nil},
		pFMerge:                      &PipelinerPFMergeMethod{source: nil},
		xTrimMinIDApprox:             &PipelinerXTrimMinIDApproxMethod{source: nil},
		fTConfigSet:                  &PipelinerFTConfigSetMethod{source: nil},
		sPublish:                     &PipelinerSPublishMethod{source: nil},
		tDigestQuantile:              &PipelinerTDigestQuantileMethod{source: nil},
		tDigestRank:                  &PipelinerTDigestRankMethod{source: nil},
		xClaimJustID:                 &PipelinerXClaimJustIDMethod{source: nil},
		hKeys:                        &PipelinerHKeysMethod{source: nil},
		tSRevRange:                   &PipelinerTSRevRangeMethod{source: nil},
		bFMExists:                    &PipelinerBFMExistsMethod{source: nil},
		cMSMergeWithWeight:           &PipelinerCMSMergeWithWeightMethod{source: nil},
		scriptKill:                   &PipelinerScriptKillMethod{source: nil},
		lPop:                         &PipelinerLPopMethod{source: nil},
		clusterDelSlotsRange:         &PipelinerClusterDelSlotsRangeMethod{source: nil},
		tDigestMerge:                 &PipelinerTDigestMergeMethod{source: nil},
		restoreReplace:               &PipelinerRestoreReplaceMethod{source: nil},
		exec:                         &PipelinerExecMethod{source: nil},
		xTrimMinIDApproxMode:         &PipelinerXTrimMinIDApproxModeMethod{source: nil},
		jSONArrAppend:                &PipelinerJSONArrAppendMethod{source: nil},
		geoDist:                      &PipelinerGeoDistMethod{source: nil},
		tDigestMax:                   &PipelinerTDigestMaxMethod{source: nil},
		fTConfigGet:                  &PipelinerFTConfigGetMethod{source: nil},
		setBit:                       &PipelinerSetBitMethod{source: nil},
		fTAggregate:                  &PipelinerFTAggregateMethod{source: nil},
		hIncrByFloat:                 &PipelinerHIncrByFloatMethod{source: nil},
		sIsMember:                    &PipelinerSIsMemberMethod{source: nil},
		zAddArgsIncr:                 &PipelinerZAddArgsIncrMethod{source: nil},
		zDiffStore:                   &PipelinerZDiffStoreMethod{source: nil},
		xReadStreams:                 &PipelinerXReadStreamsMethod{source: nil},
		lInsertAfter:                 &PipelinerLInsertAfterMethod{source: nil},
		incr:                         &PipelinerIncrMethod{source: nil},
		zMPop:                        &PipelinerZMPopMethod{source: nil},
		tSMRevRange:                  &PipelinerTSMRevRangeMethod{source: nil},
		lInsert:                      &PipelinerLInsertMethod{source: nil},
		sInter:                       &PipelinerSInterMethod{source: nil},
		cFDel:                        &PipelinerCFDelMethod{source: nil},
		zRevRangeByScoreWithScores:   &PipelinerZRevRangeByScoreWithScoresMethod{source: nil},
		bZPopMin:                     &PipelinerBZPopMinMethod{source: nil},
		rename:                       &PipelinerRenameMethod{source: nil},
		tSAlter:                      &PipelinerTSAlterMethod{source: nil},
		aCLDryRun:                    &PipelinerACLDryRunMethod{source: nil},
		fT_List:                      &PipelinerFT_ListMethod{source: nil},
		hPExpireWithArgs:             &PipelinerHPExpireWithArgsMethod{source: nil},
		clusterMyShardID:             &PipelinerClusterMyShardIDMethod{source: nil},
		pFCount:                      &PipelinerPFCountMethod{source: nil},
		move:                         &PipelinerMoveMethod{source: nil},
		clusterLinks:                 &PipelinerClusterLinksMethod{source: nil},
		vLinksWithScores:             &PipelinerVLinksWithScoresMethod{source: nil},
		rPop:                         &PipelinerRPopMethod{source: nil},
		zAddXX:                       &PipelinerZAddXXMethod{source: nil},
		geoPos:                       &PipelinerGeoPosMethod{source: nil},
		xTrimMaxLenMode:              &PipelinerXTrimMaxLenModeMethod{source: nil},
		hPExpireAtWithArgs:           &PipelinerHPExpireAtWithArgsMethod{source: nil},
		xDel:                         &PipelinerXDelMethod{source: nil},
		evalSha:                      &PipelinerEvalShaMethod{source: nil},
		lLen:                         &PipelinerLLenMethod{source: nil},
		zAddNX:                       &PipelinerZAddNXMethod{source: nil},
		hPExpireTime:                 &PipelinerHPExpireTimeMethod{source: nil},
		authACL:                      &PipelinerAuthACLMethod{source: nil},
		copy:                         &PipelinerCopyMethod{source: nil},
		hSetNX:                       &PipelinerHSetNXMethod{source: nil},
		fTSpellCheckWithArgs:         &PipelinerFTSpellCheckWithArgsMethod{source: nil},
		vSimWithArgsWithScores:       &PipelinerVSimWithArgsWithScoresMethod{source: nil},
		sScan:                        &PipelinerSScanMethod{source: nil},
		zRangeArgsWithScores:         &PipelinerZRangeArgsWithScoresMethod{source: nil},
		fCall:                        &PipelinerFCallMethod{source: nil},
		sMIsMember:                   &PipelinerSMIsMemberMethod{source: nil},
		xAutoClaim:                   &PipelinerXAutoClaimMethod{source: nil},
		xInfoConsumers:               &PipelinerXInfoConsumersMethod{source: nil},
		tSCreateRuleWithArgs:         &PipelinerTSCreateRuleWithArgsMethod{source: nil},
		sDiffStore:                   &PipelinerSDiffStoreMethod{source: nil},
		cFExists:                     &PipelinerCFExistsMethod{source: nil},
		ping:                         &PipelinerPingMethod{source: nil},
		topKQuery:                    &PipelinerTopKQueryMethod{source: nil},
		jSONGet:                      &PipelinerJSONGetMethod{source: nil},
		jSONStrLen:                   &PipelinerJSONStrLenMethod{source: nil},
		zUnionWithScores:             &PipelinerZUnionWithScoresMethod{source: nil},
		zIncrBy:                      &PipelinerZIncrByMethod{source: nil},
		vClearAttributes:             &PipelinerVClearAttributesMethod{source: nil},
		xGroupCreateMkStream:         &PipelinerXGroupCreateMkStreamMethod{source: nil},
		hLen:                         &PipelinerHLenMethod{source: nil},
		tDigestByRevRank:             &PipelinerTDigestByRevRankMethod{source: nil},
		expireAt:                     &PipelinerExpireAtMethod{source: nil},
		sortStore:                    &PipelinerSortStoreMethod{source: nil},
		vEmb:                         &PipelinerVEmbMethod{source: nil},
		zRevRankWithScore:            &PipelinerZRevRankWithScoreMethod{source: nil},
		tSCreate:                     &PipelinerTSCreateMethod{source: nil},
		clusterMyID:                  &PipelinerClusterMyIDMethod{source: nil},
		lIndex:                       &PipelinerLIndexMethod{source: nil},
		cFMExists:                    &PipelinerCFMExistsMethod{source: nil},
		sMove:                        &PipelinerSMoveMethod{source: nil},
		zInter:                       &PipelinerZInterMethod{source: nil},
		dBSize:                       &PipelinerDBSizeMethod{source: nil},
		hTTL:                         &PipelinerHTTLMethod{source: nil},
		bgSave:                       &PipelinerBgSaveMethod{source: nil},
		clusterCountFailureReports:   &PipelinerClusterCountFailureReportsMethod{source: nil},
		hGet:                         &PipelinerHGetMethod{source: nil},
		hExpire:                      &PipelinerHExpireMethod{source: nil},
		vGetAttr:                     &PipelinerVGetAttrMethod{source: nil},
		lSet:                         &PipelinerLSetMethod{source: nil},
		clientUnblock:                &PipelinerClientUnblockMethod{source: nil},
		cFReserveWithArgs:            &PipelinerCFReserveWithArgsMethod{source: nil},
		setNX:                        &PipelinerSetNXMethod{source: nil},
		clusterResetHard:             &PipelinerClusterResetHardMethod{source: nil},
		topKReserve:                  &PipelinerTopKReserveMethod{source: nil},
		zPopMin:                      &PipelinerZPopMinMethod{source: nil},
		xInfoStreamFull:              &PipelinerXInfoStreamFullMethod{source: nil},
		process:                      &PipelinerProcessMethod{source: nil},
		lPush:                        &PipelinerLPushMethod{source: nil},
		topKInfo:                     &PipelinerTopKInfoMethod{source: nil},
		bFCard:                       &PipelinerBFCardMethod{source: nil},
		zAddLT:                       &PipelinerZAddLTMethod{source: nil},
		discard:                      &PipelinerDiscardMethod{source: nil},
		bFScanDump:                   &PipelinerBFScanDumpMethod{source: nil},
		tSInfoWithArgs:               &PipelinerTSInfoWithArgsMethod{source: nil},
		commandList:                  &PipelinerCommandListMethod{source: nil},
		tDigestMin:                   &PipelinerTDigestMinMethod{source: nil},
		jSONArrLen:                   &PipelinerJSONArrLenMethod{source: nil},
		zDiffWithScores:              &PipelinerZDiffWithScoresMethod{source: nil},
		xGroupSetID:                  &PipelinerXGroupSetIDMethod{source: nil},
		clusterShards:                &PipelinerClusterShardsMethod{source: nil},
		zRangeStore:                  &PipelinerZRangeStoreMethod{source: nil},
		zRangeWithScores:             &PipelinerZRangeWithScoresMethod{source: nil},
		hGetEX:                       &PipelinerHGetEXMethod{source: nil},
		functionList:                 &PipelinerFunctionListMethod{source: nil},
		tSMGet:                       &PipelinerTSMGetMethod{source: nil},
		getDel:                       &PipelinerGetDelMethod{source: nil},
		fTTagVals:                    &PipelinerFTTagValsMethod{source: nil},
		clientUnblockWithError:       &PipelinerClientUnblockWithErrorMethod{source: nil},
		decrBy:                       &PipelinerDecrByMethod{source: nil},
		tSAdd:                        &PipelinerTSAddMethod{source: nil},
		tDigestTrimmedMean:           &PipelinerTDigestTrimmedMeanMethod{source: nil},
		debugObject:                  &PipelinerDebugObjectMethod{source: nil},
		hPTTL:                        &PipelinerHPTTLMethod{source: nil},
		zUnionStore:                  &PipelinerZUnionStoreMethod{source: nil},
		sort:                         &PipelinerSortMethod{source: nil},
		pFAdd:                        &PipelinerPFAddMethod{source: nil},
		bitOpDiff:                    &PipelinerBitOpDiffMethod{source: nil},
		hExists:                      &PipelinerHExistsMethod{source: nil},
		bgRewriteAOF:                 &PipelinerBgRewriteAOFMethod{source: nil},
		mGet:                         &PipelinerMGetMethod{source: nil},
		publish:                      &PipelinerPublishMethod{source: nil},
		functionDump:                 &PipelinerFunctionDumpMethod{source: nil},
		pTTL:                         &PipelinerPTTLMethod{source: nil},
		xAckDel:                      &PipelinerXAckDelMethod{source: nil},
		bLMove:                       &PipelinerBLMoveMethod{source: nil},
		jSONDel:                      &PipelinerJSONDelMethod{source: nil},
		zMScore:                      &PipelinerZMScoreMethod{source: nil},
		functionDelete:               &PipelinerFunctionDeleteMethod{source: nil},
		xInfoGroups:                  &PipelinerXInfoGroupsMethod{source: nil},
		bFReserveExpansion:           &PipelinerBFReserveExpansionMethod{source: nil},
		zLexCount:                    &PipelinerZLexCountMethod{source: nil},
		jSONClear:                    &PipelinerJSONClearMethod{source: nil},
		jSONStrAppend:                &PipelinerJSONStrAppendMethod{source: nil},
		geoAdd:                       &PipelinerGeoAddMethod{source: nil},
		auth:                         &PipelinerAuthMethod{source: nil},
		tSCreateRule:                 &PipelinerTSCreateRuleMethod{source: nil},
		fTAliasAdd:                   &PipelinerFTAliasAddMethod{source: nil},
		hExpireWithArgs:              &PipelinerHExpireWithArgsMethod{source: nil},
		clusterSaveConfig:            &PipelinerClusterSaveConfigMethod{source: nil},
		vLinks:                       &PipelinerVLinksMethod{source: nil},
		xRangeN:                      &PipelinerXRangeNMethod{source: nil},
		geoSearchStore:               &PipelinerGeoSearchStoreMethod{source: nil},
		vAdd:                         &PipelinerVAddMethod{source: nil},
		xRead:                        &PipelinerXReadMethod{source: nil},
		bFExists:                     &PipelinerBFExistsMethod{source: nil},
		configSet:                    &PipelinerConfigSetMethod{source: nil},
		set:                          &PipelinerSetMethod{source: nil},
		lRem:                         &PipelinerLRemMethod{source: nil},
		clientSetInfo:                &PipelinerClientSetInfoMethod{source: nil},
		hExpireTime:                  &PipelinerHExpireTimeMethod{source: nil},
		zRevRangeByScore:             &PipelinerZRevRangeByScoreMethod{source: nil},
		xRange:                       &PipelinerXRangeMethod{source: nil},
		functionKill:                 &PipelinerFunctionKillMethod{source: nil},
		zUnion:                       &PipelinerZUnionMethod{source: nil},
		aCLDelUser:                   &PipelinerACLDelUserMethod{source: nil},
		hGetAll:                      &PipelinerHGetAllMethod{source: nil},
		tSQueryIndex:                 &PipelinerTSQueryIndexMethod{source: nil},
		clusterResetSoft:             &PipelinerClusterResetSoftMethod{source: nil},
		vRandMemberCount:             &PipelinerVRandMemberCountMethod{source: nil},
		clusterInfo:                  &PipelinerClusterInfoMethod{source: nil},
		jSONArrPop:                   &PipelinerJSONArrPopMethod{source: nil},
		slaveOf:                      &PipelinerSlaveOfMethod{source: nil},
		cFReserveExpansion:           &PipelinerCFReserveExpansionMethod{source: nil},
		lTrim:                        &PipelinerLTrimMethod{source: nil},
		tDigestAdd:                   &PipelinerTDigestAddMethod{source: nil},
		cFReserveMaxIterations:       &PipelinerCFReserveMaxIterationsMethod{source: nil},
		xRevRange:                    &PipelinerXRevRangeMethod{source: nil},
		zScore:                       &PipelinerZScoreMethod{source: nil},
		xAdd:                         &PipelinerXAddMethod{source: nil},
		jSONArrInsert:                &PipelinerJSONArrInsertMethod{source: nil},
		zRevRangeWithScores:          &PipelinerZRevRangeWithScoresMethod{source: nil},
		fTAliasDel:                   &PipelinerFTAliasDelMethod{source: nil},
		jSONObjLen:                   &PipelinerJSONObjLenMethod{source: nil},
		xPending:                     &PipelinerXPendingMethod{source: nil},
		bZMPop:                       &PipelinerBZMPopMethod{source: nil},
		geoRadiusByMemberStore:       &PipelinerGeoRadiusByMemberStoreMethod{source: nil},
		tSRangeWithArgs:              &PipelinerTSRangeWithArgsMethod{source: nil},
		tSRange:                      &PipelinerTSRangeMethod{source: nil},
		xTrimMaxLen:                  &PipelinerXTrimMaxLenMethod{source: nil},
		zInterCard:                   &PipelinerZInterCardMethod{source: nil},
		scriptExists:                 &PipelinerScriptExistsMethod{source: nil},
		lPosCount:                    &PipelinerLPosCountMethod{source: nil},
		zInterStore:                  &PipelinerZInterStoreMethod{source: nil},
		bFMAdd:                       &PipelinerBFMAddMethod{source: nil},
		eval:                         &PipelinerEvalMethod{source: nil},
		tSMRange:                     &PipelinerTSMRangeMethod{source: nil},
		expireXX:                     &PipelinerExpireXXMethod{source: nil},
		bitOpOne:                     &PipelinerBitOpOneMethod{source: nil},
		hRandFieldWithValues:         &PipelinerHRandFieldWithValuesMethod{source: nil},
		clientKillByFilter:           &PipelinerClientKillByFilterMethod{source: nil},
		cFInsert:                     &PipelinerCFInsertMethod{source: nil},
		tSGet:                        &PipelinerTSGetMethod{source: nil},
		expireGT:                     &PipelinerExpireGTMethod{source: nil},
		jSONDebugMemory:              &PipelinerJSONDebugMemoryMethod{source: nil},
		jSONArrTrimWithArgs:          &PipelinerJSONArrTrimWithArgsMethod{source: nil},
		zRandMemberWithScores:        &PipelinerZRandMemberWithScoresMethod{source: nil},
		objectFreq:                   &PipelinerObjectFreqMethod{source: nil},
		flushAllAsync:                &PipelinerFlushAllAsyncMethod{source: nil},
		vSetAttr:                     &PipelinerVSetAttrMethod{source: nil},
		geoSearchLocation:            &PipelinerGeoSearchLocationMethod{source: nil},
		clusterGetKeysInSlot:         &PipelinerClusterGetKeysInSlotMethod{source: nil},
		hSet:                         &PipelinerHSetMethod{source: nil},
		pExpireAt:                    &PipelinerPExpireAtMethod{source: nil},
		shutdownSave:                 &PipelinerShutdownSaveMethod{source: nil},
		tSMRangeWithArgs:             &PipelinerTSMRangeWithArgsMethod{source: nil},
		jSONObjKeys:                  &PipelinerJSONObjKeysMethod{source: nil},
		xTrimMinID:                   &PipelinerXTrimMinIDMethod{source: nil},
		bitPos:                       &PipelinerBitPosMethod{source: nil},
		hello:                        &PipelinerHelloMethod{source: nil},
		time:                         &PipelinerTimeMethod{source: nil},
		pExpire:                      &PipelinerPExpireMethod{source: nil},
		xGroupDelConsumer:            &PipelinerXGroupDelConsumerMethod{source: nil},
		tDigestCreate:                &PipelinerTDigestCreateMethod{source: nil},
		fTDictDump:                   &PipelinerFTDictDumpMethod{source: nil},
		fTSynUpdate:                  &PipelinerFTSynUpdateMethod{source: nil},
		info:                         &PipelinerInfoMethod{source: nil},
		rPopCount:                    &PipelinerRPopCountMethod{source: nil},
	}
}

func NewPipelinerClassFrom(source v9src.Pipeliner) data.ClassStmt {
	return &PipelinerClass{
		source:                       source,
		zAddGT:                       &PipelinerZAddGTMethod{source: source},
		restoreReplace:               &PipelinerRestoreReplaceMethod{source: source},
		vSimWithScores:               &PipelinerVSimWithScoresMethod{source: source},
		fTConfigGet:                  &PipelinerFTConfigGetMethod{source: source},
		zRangeStore:                  &PipelinerZRangeStoreMethod{source: source},
		fTInfo:                       &PipelinerFTInfoMethod{source: source},
		lRange:                       &PipelinerLRangeMethod{source: source},
		bFInfoSize:                   &PipelinerBFInfoSizeMethod{source: source},
		zUnionStore:                  &PipelinerZUnionStoreMethod{source: source},
		bRPopLPush:                   &PipelinerBRPopLPushMethod{source: source},
		authACL:                      &PipelinerAuthACLMethod{source: source},
		slaveOf:                      &PipelinerSlaveOfMethod{source: source},
		bitPos:                       &PipelinerBitPosMethod{source: source},
		sRandMember:                  &PipelinerSRandMemberMethod{source: source},
		clusterCountFailureReports:   &PipelinerClusterCountFailureReportsMethod{source: source},
		bFInfoFilters:                &PipelinerBFInfoFiltersMethod{source: source},
		xPendingExt:                  &PipelinerXPendingExtMethod{source: source},
		topKAdd:                      &PipelinerTopKAddMethod{source: source},
		geoPos:                       &PipelinerGeoPosMethod{source: source},
		fTCursorDel:                  &PipelinerFTCursorDelMethod{source: source},
		lInsert:                      &PipelinerLInsertMethod{source: source},
		zCount:                       &PipelinerZCountMethod{source: source},
		zRankWithScore:               &PipelinerZRankWithScoreMethod{source: source},
		jSONStrLen:                   &PipelinerJSONStrLenMethod{source: source},
		lInsertBefore:                &PipelinerLInsertBeforeMethod{source: source},
		zRemRangeByRank:              &PipelinerZRemRangeByRankMethod{source: source},
		fTDictAdd:                    &PipelinerFTDictAddMethod{source: source},
		pFCount:                      &PipelinerPFCountMethod{source: source},
		discard:                      &PipelinerDiscardMethod{source: source},
		jSONArrPop:                   &PipelinerJSONArrPopMethod{source: source},
		time:                         &PipelinerTimeMethod{source: source},
		lPush:                        &PipelinerLPushMethod{source: source},
		jSONMerge:                    &PipelinerJSONMergeMethod{source: source},
		zRevRangeWithScores:          &PipelinerZRevRangeWithScoresMethod{source: source},
		tSCreateRule:                 &PipelinerTSCreateRuleMethod{source: source},
		tSDecrByWithArgs:             &PipelinerTSDecrByWithArgsMethod{source: source},
		jSONDebugMemory:              &PipelinerJSONDebugMemoryMethod{source: source},
		jSONArrIndexWithArgs:         &PipelinerJSONArrIndexWithArgsMethod{source: source},
		bitCount:                     &PipelinerBitCountMethod{source: source},
		xInfoStream:                  &PipelinerXInfoStreamMethod{source: source},
		xTrimMinID:                   &PipelinerXTrimMinIDMethod{source: source},
		hPersist:                     &PipelinerHPersistMethod{source: source},
		clusterMyShardID:             &PipelinerClusterMyShardIDMethod{source: source},
		cMSIncrBy:                    &PipelinerCMSIncrByMethod{source: source},
		tDigestAdd:                   &PipelinerTDigestAddMethod{source: source},
		tDigestMin:                   &PipelinerTDigestMinMethod{source: source},
		clusterGetKeysInSlot:         &PipelinerClusterGetKeysInSlotMethod{source: source},
		lMove:                        &PipelinerLMoveMethod{source: source},
		clusterShards:                &PipelinerClusterShardsMethod{source: source},
		bFMAdd:                       &PipelinerBFMAddMethod{source: source},
		xReadStreams:                 &PipelinerXReadStreamsMethod{source: source},
		functionKill:                 &PipelinerFunctionKillMethod{source: source},
		lastSave:                     &PipelinerLastSaveMethod{source: source},
		cMSInfo:                      &PipelinerCMSInfoMethod{source: source},
		xRevRange:                    &PipelinerXRevRangeMethod{source: source},
		functionDelete:               &PipelinerFunctionDeleteMethod{source: source},
		incrBy:                       &PipelinerIncrByMethod{source: source},
		expireLT:                     &PipelinerExpireLTMethod{source: source},
		functionLoad:                 &PipelinerFunctionLoadMethod{source: source},
		tDigestInfo:                  &PipelinerTDigestInfoMethod{source: source},
		geoSearch:                    &PipelinerGeoSearchMethod{source: source},
		hExpireTime:                  &PipelinerHExpireTimeMethod{source: source},
		lPopCount:                    &PipelinerLPopCountMethod{source: source},
		zRandMemberWithScores:        &PipelinerZRandMemberWithScoresMethod{source: source},
		getEx:                        &PipelinerGetExMethod{source: source},
		jSONSet:                      &PipelinerJSONSetMethod{source: source},
		rPush:                        &PipelinerRPushMethod{source: source},
		sInter:                       &PipelinerSInterMethod{source: source},
		cFMExists:                    &PipelinerCFMExistsMethod{source: source},
		jSONArrInsert:                &PipelinerJSONArrInsertMethod{source: source},
		fT_List:                      &PipelinerFT_ListMethod{source: source},
		vDim:                         &PipelinerVDimMethod{source: source},
		rPopLPush:                    &PipelinerRPopLPushMethod{source: source},
		fTSynUpdateWithArgs:          &PipelinerFTSynUpdateWithArgsMethod{source: source},
		touch:                        &PipelinerTouchMethod{source: source},
		aCLLogReset:                  &PipelinerACLLogResetMethod{source: source},
		functionLoadReplace:          &PipelinerFunctionLoadReplaceMethod{source: source},
		aCLLog:                       &PipelinerACLLogMethod{source: source},
		vRandMemberCount:             &PipelinerVRandMemberCountMethod{source: source},
		hExpireWithArgs:              &PipelinerHExpireWithArgsMethod{source: source},
		cMSMerge:                     &PipelinerCMSMergeMethod{source: source},
		hGetAll:                      &PipelinerHGetAllMethod{source: source},
		tSCreateRuleWithArgs:         &PipelinerTSCreateRuleWithArgsMethod{source: source},
		keys:                         &PipelinerKeysMethod{source: source},
		xTrimMaxLenApprox:            &PipelinerXTrimMaxLenApproxMethod{source: source},
		getBit:                       &PipelinerGetBitMethod{source: source},
		xRangeN:                      &PipelinerXRangeNMethod{source: source},
		xGroupSetID:                  &PipelinerXGroupSetIDMethod{source: source},
		lRem:                         &PipelinerLRemMethod{source: source},
		append:                       &PipelinerAppendMethod{source: source},
		sDiffStore:                   &PipelinerSDiffStoreMethod{source: source},
		clientKill:                   &PipelinerClientKillMethod{source: source},
		tSRevRangeWithArgs:           &PipelinerTSRevRangeWithArgsMethod{source: source},
		bitPosSpan:                   &PipelinerBitPosSpanMethod{source: source},
		zMScore:                      &PipelinerZMScoreMethod{source: source},
		clientPause:                  &PipelinerClientPauseMethod{source: source},
		bFAdd:                        &PipelinerBFAddMethod{source: source},
		mSet:                         &PipelinerMSetMethod{source: source},
		vAdd:                         &PipelinerVAddMethod{source: source},
		bitOpDiff1:                   &PipelinerBitOpDiff1Method{source: source},
		_select:                      &PipelinerSelectMethod{source: source},
		hMGet:                        &PipelinerHMGetMethod{source: source},
		jSONSetMode:                  &PipelinerJSONSetModeMethod{source: source},
		hExpireAtWithArgs:            &PipelinerHExpireAtWithArgsMethod{source: source},
		bLMPop:                       &PipelinerBLMPopMethod{source: source},
		swapDB:                       &PipelinerSwapDBMethod{source: source},
		hPExpireAt:                   &PipelinerHPExpireAtMethod{source: source},
		move:                         &PipelinerMoveMethod{source: source},
		vRandMember:                  &PipelinerVRandMemberMethod{source: source},
		bZPopMin:                     &PipelinerBZPopMinMethod{source: source},
		readOnly:                     &PipelinerReadOnlyMethod{source: source},
		clientID:                     &PipelinerClientIDMethod{source: source},
		aCLSetUser:                   &PipelinerACLSetUserMethod{source: source},
		jSONGet:                      &PipelinerJSONGetMethod{source: source},
		zRandMember:                  &PipelinerZRandMemberMethod{source: source},
		sPublish:                     &PipelinerSPublishMethod{source: source},
		clusterForget:                &PipelinerClusterForgetMethod{source: source},
		jSONMSetArgs:                 &PipelinerJSONMSetArgsMethod{source: source},
		zDiffWithScores:              &PipelinerZDiffWithScoresMethod{source: source},
		jSONClear:                    &PipelinerJSONClearMethod{source: source},
		expireAt:                     &PipelinerExpireAtMethod{source: source},
		clusterMyID:                  &PipelinerClusterMyIDMethod{source: source},
		sRandMemberN:                 &PipelinerSRandMemberNMethod{source: source},
		expireTime:                   &PipelinerExpireTimeMethod{source: source},
		exists:                       &PipelinerExistsMethod{source: source},
		hSetNX:                       &PipelinerHSetNXMethod{source: source},
		sMove:                        &PipelinerSMoveMethod{source: source},
		get:                          &PipelinerGetMethod{source: source},
		flushDBAsync:                 &PipelinerFlushDBAsyncMethod{source: source},
		zRemRangeByScore:             &PipelinerZRemRangeByScoreMethod{source: source},
		tSMRevRangeWithArgs:          &PipelinerTSMRevRangeWithArgsMethod{source: source},
		tTL:                          &PipelinerTTLMethod{source: source},
		tDigestQuantile:              &PipelinerTDigestQuantileMethod{source: source},
		sortRO:                       &PipelinerSortROMethod{source: source},
		topKListWithCount:            &PipelinerTopKListWithCountMethod{source: source},
		zUnion:                       &PipelinerZUnionMethod{source: source},
		lSet:                         &PipelinerLSetMethod{source: source},
		zRangeByScore:                &PipelinerZRangeByScoreMethod{source: source},
		aCLCat:                       &PipelinerACLCatMethod{source: source},
		jSONType:                     &PipelinerJSONTypeMethod{source: source},
		len:                          &PipelinerLenMethod{source: source},
		jSONToggle:                   &PipelinerJSONToggleMethod{source: source},
		fTAggregateWithArgs:          &PipelinerFTAggregateWithArgsMethod{source: source},
		tSInfoWithArgs:               &PipelinerTSInfoWithArgsMethod{source: source},
		geoSearchStore:               &PipelinerGeoSearchStoreMethod{source: source},
		xTrimMaxLenMode:              &PipelinerXTrimMaxLenModeMethod{source: source},
		clusterFailover:              &PipelinerClusterFailoverMethod{source: source},
		hRandField:                   &PipelinerHRandFieldMethod{source: source},
		rename:                       &PipelinerRenameMethod{source: source},
		jSONNumIncrBy:                &PipelinerJSONNumIncrByMethod{source: source},
		decrBy:                       &PipelinerDecrByMethod{source: source},
		pFMerge:                      &PipelinerPFMergeMethod{source: source},
		clusterSaveConfig:            &PipelinerClusterSaveConfigMethod{source: source},
		jSONArrTrimWithArgs:          &PipelinerJSONArrTrimWithArgsMethod{source: source},
		zRange:                       &PipelinerZRangeMethod{source: source},
		tSIncrBy:                     &PipelinerTSIncrByMethod{source: source},
		lIndex:                       &PipelinerLIndexMethod{source: source},
		xAckDel:                      &PipelinerXAckDelMethod{source: source},
		info:                         &PipelinerInfoMethod{source: source},
		topKReserve:                  &PipelinerTopKReserveMethod{source: source},
		tDigestRank:                  &PipelinerTDigestRankMethod{source: source},
		hScanNoValues:                &PipelinerHScanNoValuesMethod{source: source},
		tDigestCreateWithCompression: &PipelinerTDigestCreateWithCompressionMethod{source: source},
		bgRewriteAOF:                 &PipelinerBgRewriteAOFMethod{source: source},
		lCS:                          &PipelinerLCSMethod{source: source},
		tSDel:                        &PipelinerTSDelMethod{source: source},
		bFScanDump:                   &PipelinerBFScanDumpMethod{source: source},
		vGetAttr:                     &PipelinerVGetAttrMethod{source: source},
		zPopMin:                      &PipelinerZPopMinMethod{source: source},
		hPExpireWithArgs:             &PipelinerHPExpireWithArgsMethod{source: source},
		zAddArgs:                     &PipelinerZAddArgsMethod{source: source},
		copy:                         &PipelinerCopyMethod{source: source},
		command:                      &PipelinerCommandMethod{source: source},
		tDigestMerge:                 &PipelinerTDigestMergeMethod{source: source},
		cFScanDump:                   &PipelinerCFScanDumpMethod{source: source},
		fTDropIndexWithArgs:          &PipelinerFTDropIndexWithArgsMethod{source: source},
		tDigestByRevRank:             &PipelinerTDigestByRevRankMethod{source: source},
		sInterCard:                   &PipelinerSInterCardMethod{source: source},
		fTConfigSet:                  &PipelinerFTConfigSetMethod{source: source},
		zRemRangeByLex:               &PipelinerZRemRangeByLexMethod{source: source},
		vClearAttributes:             &PipelinerVClearAttributesMethod{source: source},
		xInfoStreamFull:              &PipelinerXInfoStreamFullMethod{source: source},
		echo:                         &PipelinerEchoMethod{source: source},
		process:                      &PipelinerProcessMethod{source: source},
		configRewrite:                &PipelinerConfigRewriteMethod{source: source},
		objectRefCount:               &PipelinerObjectRefCountMethod{source: source},
		configGet:                    &PipelinerConfigGetMethod{source: source},
		bitField:                     &PipelinerBitFieldMethod{source: source},
		bZPopMax:                     &PipelinerBZPopMaxMethod{source: source},
		zIncrBy:                      &PipelinerZIncrByMethod{source: source},
		zDiffStore:                   &PipelinerZDiffStoreMethod{source: source},
		hPExpireTime:                 &PipelinerHPExpireTimeMethod{source: source},
		bFInfo:                       &PipelinerBFInfoMethod{source: source},
		sMembersMap:                  &PipelinerSMembersMapMethod{source: source},
		pubSubNumSub:                 &PipelinerPubSubNumSubMethod{source: source},
		do:                           &PipelinerDoMethod{source: source},
		clusterMeet:                  &PipelinerClusterMeetMethod{source: source},
		moduleLoadex:                 &PipelinerModuleLoadexMethod{source: source},
		setBit:                       &PipelinerSetBitMethod{source: source},
		tSAddWithArgs:                &PipelinerTSAddWithArgsMethod{source: source},
		quit:                         &PipelinerQuitMethod{source: source},
		tSGet:                        &PipelinerTSGetMethod{source: source},
		tDigestReset:                 &PipelinerTDigestResetMethod{source: source},
		geoRadiusByMemberStore:       &PipelinerGeoRadiusByMemberStoreMethod{source: source},
		xTrimMaxLen:                  &PipelinerXTrimMaxLenMethod{source: source},
		commandGetKeys:               &PipelinerCommandGetKeysMethod{source: source},
		tSInfo:                       &PipelinerTSInfoMethod{source: source},
		pipeline:                     &PipelinerPipelineMethod{source: source},
		zInterWithScores:             &PipelinerZInterWithScoresMethod{source: source},
		tSMRange:                     &PipelinerTSMRangeMethod{source: source},
		clusterCountKeysInSlot:       &PipelinerClusterCountKeysInSlotMethod{source: source},
		hStrLen:                      &PipelinerHStrLenMethod{source: source},
		lPosCount:                    &PipelinerLPosCountMethod{source: source},
		geoAdd:                       &PipelinerGeoAddMethod{source: source},
		tDigestRevRank:               &PipelinerTDigestRevRankMethod{source: source},
		hGetEXWithArgs:               &PipelinerHGetEXWithArgsMethod{source: source},
		cMSQuery:                     &PipelinerCMSQueryMethod{source: source},
		cFReserveBucketSize:          &PipelinerCFReserveBucketSizeMethod{source: source},
		geoRadius:                    &PipelinerGeoRadiusMethod{source: source},
		topKList:                     &PipelinerTopKListMethod{source: source},
		xAck:                         &PipelinerXAckMethod{source: source},
		persist:                      &PipelinerPersistMethod{source: source},
		vAddWithArgs:                 &PipelinerVAddWithArgsMethod{source: source},
		pubSubNumPat:                 &PipelinerPubSubNumPatMethod{source: source},
		jSONArrAppend:                &PipelinerJSONArrAppendMethod{source: source},
		pubSubShardNumSub:            &PipelinerPubSubShardNumSubMethod{source: source},
		cFInfo:                       &PipelinerCFInfoMethod{source: source},
		objectEncoding:               &PipelinerObjectEncodingMethod{source: source},
		clusterDelSlots:              &PipelinerClusterDelSlotsMethod{source: source},
		lPushX:                       &PipelinerLPushXMethod{source: source},
		functionFlush:                &PipelinerFunctionFlushMethod{source: source},
		fTSynDump:                    &PipelinerFTSynDumpMethod{source: source},
		sMembers:                     &PipelinerSMembersMethod{source: source},
		xTrimMinIDApproxMode:         &PipelinerXTrimMinIDApproxModeMethod{source: source},
		clientUnblockWithError:       &PipelinerClientUnblockWithErrorMethod{source: source},
		bitOpAnd:                     &PipelinerBitOpAndMethod{source: source},
		hIncrByFloat:                 &PipelinerHIncrByFloatMethod{source: source},
		vSetAttr:                     &PipelinerVSetAttrMethod{source: source},
		sUnion:                       &PipelinerSUnionMethod{source: source},
		xInfoGroups:                  &PipelinerXInfoGroupsMethod{source: source},
		fTTagVals:                    &PipelinerFTTagValsMethod{source: source},
		bFExists:                     &PipelinerBFExistsMethod{source: source},
		migrate:                      &PipelinerMigrateMethod{source: source},
		zRevRankWithScore:            &PipelinerZRevRankWithScoreMethod{source: source},
		zAddXX:                       &PipelinerZAddXXMethod{source: source},
		hello:                        &PipelinerHelloMethod{source: source},
		zRangeArgs:                   &PipelinerZRangeArgsMethod{source: source},
		fTExplainWithArgs:            &PipelinerFTExplainWithArgsMethod{source: source},
		xClaimJustID:                 &PipelinerXClaimJustIDMethod{source: source},
		tSRange:                      &PipelinerTSRangeMethod{source: source},
		pTTL:                         &PipelinerPTTLMethod{source: source},
		jSONObjLen:                   &PipelinerJSONObjLenMethod{source: source},
		xInfoConsumers:               &PipelinerXInfoConsumersMethod{source: source},
		bitFieldRO:                   &PipelinerBitFieldROMethod{source: source},
		tSRangeWithArgs:              &PipelinerTSRangeWithArgsMethod{source: source},
		cFReserveExpansion:           &PipelinerCFReserveExpansionMethod{source: source},
		bitOpAndOr:                   &PipelinerBitOpAndOrMethod{source: source},
		sRem:                         &PipelinerSRemMethod{source: source},
		getRange:                     &PipelinerGetRangeMethod{source: source},
		bFInfoCapacity:               &PipelinerBFInfoCapacityMethod{source: source},
		cMSInitByProb:                &PipelinerCMSInitByProbMethod{source: source},
		bitOpOr:                      &PipelinerBitOpOrMethod{source: source},
		tDigestMax:                   &PipelinerTDigestMaxMethod{source: source},
		clientList:                   &PipelinerClientListMethod{source: source},
		expireNX:                     &PipelinerExpireNXMethod{source: source},
		tDigestTrimmedMean:           &PipelinerTDigestTrimmedMeanMethod{source: source},
		fTCreate:                     &PipelinerFTCreateMethod{source: source},
		xAutoClaim:                   &PipelinerXAutoClaimMethod{source: source},
		hPExpireAtWithArgs:           &PipelinerHPExpireAtWithArgsMethod{source: source},
		pFAdd:                        &PipelinerPFAddMethod{source: source},
		txPipeline:                   &PipelinerTxPipelineMethod{source: source},
		functionDump:                 &PipelinerFunctionDumpMethod{source: source},
		setRange:                     &PipelinerSetRangeMethod{source: source},
		zAddNX:                       &PipelinerZAddNXMethod{source: source},
		sUnionStore:                  &PipelinerSUnionStoreMethod{source: source},
		vCard:                        &PipelinerVCardMethod{source: source},
		getSet:                       &PipelinerGetSetMethod{source: source},
		functionStats:                &PipelinerFunctionStatsMethod{source: source},
		xGroupDelConsumer:            &PipelinerXGroupDelConsumerMethod{source: source},
		cFReserve:                    &PipelinerCFReserveMethod{source: source},
		shutdownNoSave:               &PipelinerShutdownNoSaveMethod{source: source},
		sIsMember:                    &PipelinerSIsMemberMethod{source: source},
		objectIdleTime:               &PipelinerObjectIdleTimeMethod{source: source},
		vInfo:                        &PipelinerVInfoMethod{source: source},
		zDiff:                        &PipelinerZDiffMethod{source: source},
		jSONArrLen:                   &PipelinerJSONArrLenMethod{source: source},
		vSimWithArgsWithScores:       &PipelinerVSimWithArgsWithScoresMethod{source: source},
		lMPop:                        &PipelinerLMPopMethod{source: source},
		jSONStrAppend:                &PipelinerJSONStrAppendMethod{source: source},
		save:                         &PipelinerSaveMethod{source: source},
		clusterAddSlots:              &PipelinerClusterAddSlotsMethod{source: source},
		readWrite:                    &PipelinerReadWriteMethod{source: source},
		clusterSlaves:                &PipelinerClusterSlavesMethod{source: source},
		vLinks:                       &PipelinerVLinksMethod{source: source},
		fTAlter:                      &PipelinerFTAlterMethod{source: source},
		xClaim:                       &PipelinerXClaimMethod{source: source},
		hPTTL:                        &PipelinerHPTTLMethod{source: source},
		tSRevRange:                   &PipelinerTSRevRangeMethod{source: source},
		clusterResetHard:             &PipelinerClusterResetHardMethod{source: source},
		xRead:                        &PipelinerXReadMethod{source: source},
		zRevRangeByLex:               &PipelinerZRevRangeByLexMethod{source: source},
		clientSetName:                &PipelinerClientSetNameMethod{source: source},
		bFInfoExpansion:              &PipelinerBFInfoExpansionMethod{source: source},
		hExists:                      &PipelinerHExistsMethod{source: source},
		scriptFlush:                  &PipelinerScriptFlushMethod{source: source},
		cFDel:                        &PipelinerCFDelMethod{source: source},
		zRevRangeByScore:             &PipelinerZRevRangeByScoreMethod{source: source},
		tSDeleteRule:                 &PipelinerTSDeleteRuleMethod{source: source},
		randomKey:                    &PipelinerRandomKeyMethod{source: source},
		zAdd:                         &PipelinerZAddMethod{source: source},
		topKInfo:                     &PipelinerTopKInfoMethod{source: source},
		pubSubChannels:               &PipelinerPubSubChannelsMethod{source: source},
		lTrim:                        &PipelinerLTrimMethod{source: source},
		dBSize:                       &PipelinerDBSizeMethod{source: source},
		jSONObjKeys:                  &PipelinerJSONObjKeysMethod{source: source},
		functionFlushAsync:           &PipelinerFunctionFlushAsyncMethod{source: source},
		geoSearchLocation:            &PipelinerGeoSearchLocationMethod{source: source},
		aCLDelUser:                   &PipelinerACLDelUserMethod{source: source},
		scriptKill:                   &PipelinerScriptKillMethod{source: source},
		hExpireAt:                    &PipelinerHExpireAtMethod{source: source},
		clusterAddSlotsRange:         &PipelinerClusterAddSlotsRangeMethod{source: source},
		xRange:                       &PipelinerXRangeMethod{source: source},
		fCall:                        &PipelinerFCallMethod{source: source},
		xLen:                         &PipelinerXLenMethod{source: source},
		fTSearchWithArgs:             &PipelinerFTSearchWithArgsMethod{source: source},
		flushDB:                      &PipelinerFlushDBMethod{source: source},
		configResetStat:              &PipelinerConfigResetStatMethod{source: source},
		bitOpNot:                     &PipelinerBitOpNotMethod{source: source},
		aCLDryRun:                    &PipelinerACLDryRunMethod{source: source},
		sMIsMember:                   &PipelinerSMIsMemberMethod{source: source},
		commandList:                  &PipelinerCommandListMethod{source: source},
		bFCard:                       &PipelinerBFCardMethod{source: source},
		geoHash:                      &PipelinerGeoHashMethod{source: source},
		bLPop:                        &PipelinerBLPopMethod{source: source},
		zRevRangeByScoreWithScores:   &PipelinerZRevRangeByScoreWithScoresMethod{source: source},
		zUnionWithScores:             &PipelinerZUnionWithScoresMethod{source: source},
		hKeys:                        &PipelinerHKeysMethod{source: source},
		bitOpXor:                     &PipelinerBitOpXorMethod{source: source},
		pipelined:                    &PipelinerPipelinedMethod{source: source},
		zAddLT:                       &PipelinerZAddLTMethod{source: source},
		xReadGroup:                   &PipelinerXReadGroupMethod{source: source},
		clusterDelSlotsRange:         &PipelinerClusterDelSlotsRangeMethod{source: source},
		bFInsert:                     &PipelinerBFInsertMethod{source: source},
		tDigestByRank:                &PipelinerTDigestByRankMethod{source: source},
		rPop:                         &PipelinerRPopMethod{source: source},
		memoryUsage:                  &PipelinerMemoryUsageMethod{source: source},
		zRevRank:                     &PipelinerZRevRankMethod{source: source},
		bFInfoArg:                    &PipelinerBFInfoArgMethod{source: source},
		vSim:                         &PipelinerVSimMethod{source: source},
		sortStore:                    &PipelinerSortStoreMethod{source: source},
		shutdown:                     &PipelinerShutdownMethod{source: source},
		setNX:                        &PipelinerSetNXMethod{source: source},
		pExpireAt:                    &PipelinerPExpireAtMethod{source: source},
		topKCount:                    &PipelinerTopKCountMethod{source: source},
		bitOpOne:                     &PipelinerBitOpOneMethod{source: source},
		zRangeWithScores:             &PipelinerZRangeWithScoresMethod{source: source},
		tSDecrBy:                     &PipelinerTSDecrByMethod{source: source},
		expire:                       &PipelinerExpireMethod{source: source},
		tSMRangeWithArgs:             &PipelinerTSMRangeWithArgsMethod{source: source},
		zRangeArgsWithScores:         &PipelinerZRangeArgsWithScoresMethod{source: source},
		fTSearch:                     &PipelinerFTSearchMethod{source: source},
		unlink:                       &PipelinerUnlinkMethod{source: source},
		setXX:                        &PipelinerSetXXMethod{source: source},
		clusterReplicate:             &PipelinerClusterReplicateMethod{source: source},
		xDelEx:                       &PipelinerXDelExMethod{source: source},
		cMSInitByDim:                 &PipelinerCMSInitByDimMethod{source: source},
		xGroupDestroy:                &PipelinerXGroupDestroyMethod{source: source},
		fTAliasUpdate:                &PipelinerFTAliasUpdateMethod{source: source},
		vEmb:                         &PipelinerVEmbMethod{source: source},
		cFAdd:                        &PipelinerCFAddMethod{source: source},
		hGet:                         &PipelinerHGetMethod{source: source},
		_type:                        &PipelinerTypeMethod{source: source},
		evalSha:                      &PipelinerEvalShaMethod{source: source},
		commandGetKeysAndFlags:       &PipelinerCommandGetKeysAndFlagsMethod{source: source},
		fCallRo:                      &PipelinerFCallRoMethod{source: source},
		hGetEX:                       &PipelinerHGetEXMethod{source: source},
		hExpire:                      &PipelinerHExpireMethod{source: source},
		zPopMax:                      &PipelinerZPopMaxMethod{source: source},
		hMSet:                        &PipelinerHMSetMethod{source: source},
		tDigestCreate:                &PipelinerTDigestCreateMethod{source: source},
		tSCreate:                     &PipelinerTSCreateMethod{source: source},
		zRevRange:                    &PipelinerZRevRangeMethod{source: source},
		geoRadiusByMember:            &PipelinerGeoRadiusByMemberMethod{source: source},
		xRevRangeN:                   &PipelinerXRevRangeNMethod{source: source},
		cFAddNX:                      &PipelinerCFAddNXMethod{source: source},
		zScore:                       &PipelinerZScoreMethod{source: source},
		bFReserveWithArgs:            &PipelinerBFReserveWithArgsMethod{source: source},
		clientSetInfo:                &PipelinerClientSetInfoMethod{source: source},
		tSGetWithArgs:                &PipelinerTSGetWithArgsMethod{source: source},
		hDel:                         &PipelinerHDelMethod{source: source},
		jSONMGet:                     &PipelinerJSONMGetMethod{source: source},
		scan:                         &PipelinerScanMethod{source: source},
		rPushX:                       &PipelinerRPushXMethod{source: source},
		flushAllAsync:                &PipelinerFlushAllAsyncMethod{source: source},
		hPExpire:                     &PipelinerHPExpireMethod{source: source},
		cFCount:                      &PipelinerCFCountMethod{source: source},
		hTTL:                         &PipelinerHTTLMethod{source: source},
		tSIncrByWithArgs:             &PipelinerTSIncrByWithArgsMethod{source: source},
		publish:                      &PipelinerPublishMethod{source: source},
		bFInfoItems:                  &PipelinerBFInfoItemsMethod{source: source},
		fTDictDel:                    &PipelinerFTDictDelMethod{source: source},
		lLen:                         &PipelinerLLenMethod{source: source},
		zAddArgsIncr:                 &PipelinerZAddArgsIncrMethod{source: source},
		topKIncrBy:                   &PipelinerTopKIncrByMethod{source: source},
		hVals:                        &PipelinerHValsMethod{source: source},
		fTAggregate:                  &PipelinerFTAggregateMethod{source: source},
		vLinksWithScores:             &PipelinerVLinksWithScoresMethod{source: source},
		fTAliasDel:                   &PipelinerFTAliasDelMethod{source: source},
		hGetDel:                      &PipelinerHGetDelMethod{source: source},
		jSONArrIndex:                 &PipelinerJSONArrIndexMethod{source: source},
		clusterInfo:                  &PipelinerClusterInfoMethod{source: source},
		topKQuery:                    &PipelinerTopKQueryMethod{source: source},
		evalRO:                       &PipelinerEvalROMethod{source: source},
		sortInterfaces:               &PipelinerSortInterfacesMethod{source: source},
		functionRestore:              &PipelinerFunctionRestoreMethod{source: source},
		tSAdd:                        &PipelinerTSAddMethod{source: source},
		tSMAdd:                       &PipelinerTSMAddMethod{source: source},
		pubSubShardChannels:          &PipelinerPubSubShardChannelsMethod{source: source},
		bFReserve:                    &PipelinerBFReserveMethod{source: source},
		hLen:                         &PipelinerHLenMethod{source: source},
		fTDropIndex:                  &PipelinerFTDropIndexMethod{source: source},
		xAdd:                         &PipelinerXAddMethod{source: source},
		sort:                         &PipelinerSortMethod{source: source},
		bFReserveNonScaling:          &PipelinerBFReserveNonScalingMethod{source: source},
		zInterStore:                  &PipelinerZInterStoreMethod{source: source},
		tSMGet:                       &PipelinerTSMGetMethod{source: source},
		bRPop:                        &PipelinerBRPopMethod{source: source},
		clusterSlots:                 &PipelinerClusterSlotsMethod{source: source},
		ping:                         &PipelinerPingMethod{source: source},
		hIncrBy:                      &PipelinerHIncrByMethod{source: source},
		clientUnblock:                &PipelinerClientUnblockMethod{source: source},
		xTrimMinIDApprox:             &PipelinerXTrimMinIDApproxMethod{source: source},
		sScan:                        &PipelinerSScanMethod{source: source},
		jSONForget:                   &PipelinerJSONForgetMethod{source: source},
		strLen:                       &PipelinerStrLenMethod{source: source},
		xGroupCreate:                 &PipelinerXGroupCreateMethod{source: source},
		clusterKeySlot:               &PipelinerClusterKeySlotMethod{source: source},
		debugObject:                  &PipelinerDebugObjectMethod{source: source},
		mGet:                         &PipelinerMGetMethod{source: source},
		restore:                      &PipelinerRestoreMethod{source: source},
		zRangeByLex:                  &PipelinerZRangeByLexMethod{source: source},
		cFInsert:                     &PipelinerCFInsertMethod{source: source},
		bFMExists:                    &PipelinerBFMExistsMethod{source: source},
		sInterStore:                  &PipelinerSInterStoreMethod{source: source},
		sCard:                        &PipelinerSCardMethod{source: source},
		jSONMSet:                     &PipelinerJSONMSetMethod{source: source},
		fTCursorRead:                 &PipelinerFTCursorReadMethod{source: source},
		fTSpellCheck:                 &PipelinerFTSpellCheckMethod{source: source},
		cMSMergeWithWeight:           &PipelinerCMSMergeWithWeightMethod{source: source},
		zRangeByScoreWithScores:      &PipelinerZRangeByScoreWithScoresMethod{source: source},
		xGroupCreateMkStream:         &PipelinerXGroupCreateMkStreamMethod{source: source},
		sAdd:                         &PipelinerSAddMethod{source: source},
		incr:                         &PipelinerIncrMethod{source: source},
		hRandFieldWithValues:         &PipelinerHRandFieldWithValuesMethod{source: source},
		zRank:                        &PipelinerZRankMethod{source: source},
		evalShaRO:                    &PipelinerEvalShaROMethod{source: source},
		sPop:                         &PipelinerSPopMethod{source: source},
		decr:                         &PipelinerDecrMethod{source: source},
		del:                          &PipelinerDelMethod{source: source},
		txPipelined:                  &PipelinerTxPipelinedMethod{source: source},
		slowLogGet:                   &PipelinerSlowLogGetMethod{source: source},
		xPending:                     &PipelinerXPendingMethod{source: source},
		sDiff:                        &PipelinerSDiffMethod{source: source},
		clusterNodes:                 &PipelinerClusterNodesMethod{source: source},
		pExpireTime:                  &PipelinerPExpireTimeMethod{source: source},
		hSetEX:                       &PipelinerHSetEXMethod{source: source},
		jSONDel:                      &PipelinerJSONDelMethod{source: source},
		tDigestCDF:                   &PipelinerTDigestCDFMethod{source: source},
		hScan:                        &PipelinerHScanMethod{source: source},
		configSet:                    &PipelinerConfigSetMethod{source: source},
		fTSynUpdate:                  &PipelinerFTSynUpdateMethod{source: source},
		zInter:                       &PipelinerZInterMethod{source: source},
		pExpire:                      &PipelinerPExpireMethod{source: source},
		aCLList:                      &PipelinerACLListMethod{source: source},
		hSet:                         &PipelinerHSetMethod{source: source},
		rPopCount:                    &PipelinerRPopCountMethod{source: source},
		clientGetName:                &PipelinerClientGetNameMethod{source: source},
		functionList:                 &PipelinerFunctionListMethod{source: source},
		bgSave:                       &PipelinerBgSaveMethod{source: source},
		fTSpellCheckWithArgs:         &PipelinerFTSpellCheckWithArgsMethod{source: source},
		lPos:                         &PipelinerLPosMethod{source: source},
		xDel:                         &PipelinerXDelMethod{source: source},
		zCard:                        &PipelinerZCardMethod{source: source},
		tSMRevRange:                  &PipelinerTSMRevRangeMethod{source: source},
		fTAliasAdd:                   &PipelinerFTAliasAddMethod{source: source},
		exec:                         &PipelinerExecMethod{source: source},
		clusterResetSoft:             &PipelinerClusterResetSoftMethod{source: source},
		bitOpDiff:                    &PipelinerBitOpDiffMethod{source: source},
		vRem:                         &PipelinerVRemMethod{source: source},
		cFExists:                     &PipelinerCFExistsMethod{source: source},
		topKReserveWithOptions:       &PipelinerTopKReserveWithOptionsMethod{source: source},
		fTExplain:                    &PipelinerFTExplainMethod{source: source},
		cFInsertNX:                   &PipelinerCFInsertNXMethod{source: source},
		zInterCard:                   &PipelinerZInterCardMethod{source: source},
		clusterLinks:                 &PipelinerClusterLinksMethod{source: source},
		mSetNX:                       &PipelinerMSetNXMethod{source: source},
		bFReserveExpansion:           &PipelinerBFReserveExpansionMethod{source: source},
		zRem:                         &PipelinerZRemMethod{source: source},
		clientKillByFilter:           &PipelinerClientKillByFilterMethod{source: source},
		shutdownSave:                 &PipelinerShutdownSaveMethod{source: source},
		cFReserveMaxIterations:       &PipelinerCFReserveMaxIterationsMethod{source: source},
		flushAll:                     &PipelinerFlushAllMethod{source: source},
		xAutoClaimJustID:             &PipelinerXAutoClaimJustIDMethod{source: source},
		xTrimMaxLenApproxMode:        &PipelinerXTrimMaxLenApproxModeMethod{source: source},
		tSCreateWithArgs:             &PipelinerTSCreateWithArgsMethod{source: source},
		objectFreq:                   &PipelinerObjectFreqMethod{source: source},
		aCLCatArgs:                   &PipelinerACLCatArgsMethod{source: source},
		tSQueryIndex:                 &PipelinerTSQueryIndexMethod{source: source},
		geoRadiusStore:               &PipelinerGeoRadiusStoreMethod{source: source},
		expireGT:                     &PipelinerExpireGTMethod{source: source},
		scanType:                     &PipelinerScanTypeMethod{source: source},
		getDel:                       &PipelinerGetDelMethod{source: source},
		hSetEXWithArgs:               &PipelinerHSetEXWithArgsMethod{source: source},
		bLMove:                       &PipelinerBLMoveMethod{source: source},
		xTrimMinIDMode:               &PipelinerXTrimMinIDModeMethod{source: source},
		sPopN:                        &PipelinerSPopNMethod{source: source},
		jSONArrTrim:                  &PipelinerJSONArrTrimMethod{source: source},
		fTDictDump:                   &PipelinerFTDictDumpMethod{source: source},
		bFLoadChunk:                  &PipelinerBFLoadChunkMethod{source: source},
		renameNX:                     &PipelinerRenameNXMethod{source: source},
		tSAlter:                      &PipelinerTSAlterMethod{source: source},
		dump:                         &PipelinerDumpMethod{source: source},
		xGroupCreateConsumer:         &PipelinerXGroupCreateConsumerMethod{source: source},
		setEx:                        &PipelinerSetExMethod{source: source},
		cFLoadChunk:                  &PipelinerCFLoadChunkMethod{source: source},
		incrByFloat:                  &PipelinerIncrByFloatMethod{source: source},
		scriptExists:                 &PipelinerScriptExistsMethod{source: source},
		eval:                         &PipelinerEvalMethod{source: source},
		setArgs:                      &PipelinerSetArgsMethod{source: source},
		zMPop:                        &PipelinerZMPopMethod{source: source},
		auth:                         &PipelinerAuthMethod{source: source},
		geoDist:                      &PipelinerGeoDistMethod{source: source},
		scriptLoad:                   &PipelinerScriptLoadMethod{source: source},
		lInsertAfter:                 &PipelinerLInsertAfterMethod{source: source},
		jSONGetWithArgs:              &PipelinerJSONGetWithArgsMethod{source: source},
		vSimWithArgs:                 &PipelinerVSimWithArgsMethod{source: source},
		zLexCount:                    &PipelinerZLexCountMethod{source: source},
		cFReserveWithArgs:            &PipelinerCFReserveWithArgsMethod{source: source},
		expireXX:                     &PipelinerExpireXXMethod{source: source},
		clientInfo:                   &PipelinerClientInfoMethod{source: source},
		bZMPop:                       &PipelinerBZMPopMethod{source: source},
		clientUnpause:                &PipelinerClientUnpauseMethod{source: source},
		tSMGetWithArgs:               &PipelinerTSMGetWithArgsMethod{source: source},
		set:                          &PipelinerSetMethod{source: source},
		lPop:                         &PipelinerLPopMethod{source: source},
		zScan:                        &PipelinerZScanMethod{source: source},
	}
}

type PipelinerClass struct {
	node.Node
	source                       v9src.Pipeliner
	hExpireAt                    data.Method
	xGroupCreateConsumer         data.Method
	zRemRangeByLex               data.Method
	unlink                       data.Method
	bitOpAnd                     data.Method
	vSimWithScores               data.Method
	tSDecrByWithArgs             data.Method
	tDigestCDF                   data.Method
	aCLCatArgs                   data.Method
	hTTL                         data.Method
	sUnionStore                  data.Method
	bitCount                     data.Method
	restore                      data.Method
	set                          data.Method
	xPending                     data.Method
	zRevRank                     data.Method
	lMove                        data.Method
	tSCreateWithArgs             data.Method
	tSMGet                       data.Method
	expireTime                   data.Method
	jSONArrTrim                  data.Method
	vLinks                       data.Method
	zRemRangeByRank              data.Method
	xAdd                         data.Method
	auth                         data.Method
	cMSInfo                      data.Method
	jSONArrInsert                data.Method
	jSONArrIndexWithArgs         data.Method
	zIncrBy                      data.Method
	configResetStat              data.Method
	fTDictAdd                    data.Method
	quit                         data.Method
	geoRadiusStore               data.Method
	clusterResetSoft             data.Method
	flushAllAsync                data.Method
	expireXX                     data.Method
	topKInfo                     data.Method
	bitOpDiff1                   data.Method
	cFAdd                        data.Method
	lPush                        data.Method
	moduleLoadex                 data.Method
	functionDelete               data.Method
	sInterStore                  data.Method
	setBit                       data.Method
	cFReserveExpansion           data.Method
	hello                        data.Method
	discard                      data.Method
	fTCursorRead                 data.Method
	tSInfoWithArgs               data.Method
	sCard                        data.Method
	fTSynUpdate                  data.Method
	tDigestRevRank               data.Method
	zRangeStore                  data.Method
	bFExists                     data.Method
	bFReserveWithArgs            data.Method
	zRevRangeWithScores          data.Method
	fTInfo                       data.Method
	xTrimMinIDMode               data.Method
	tDigestByRank                data.Method
	zUnion                       data.Method
	rPushX                       data.Method
	pFAdd                        data.Method
	clientKill                   data.Method
	clusterLinks                 data.Method
	clientSetInfo                data.Method
	setArgs                      data.Method
	lPopCount                    data.Method
	scanType                     data.Method
	txPipeline                   data.Method
	cFReserve                    data.Method
	sAdd                         data.Method
	clusterSaveConfig            data.Method
	xRangeN                      data.Method
	zUnionStore                  data.Method
	incr                         data.Method
	hGet                         data.Method
	cFReserveWithArgs            data.Method
	xTrimMaxLenApprox            data.Method
	hPTTL                        data.Method
	bFInfoItems                  data.Method
	clientSetName                data.Method
	jSONArrIndex                 data.Method
	pipelined                    data.Method
	sMove                        data.Method
	tSCreateRuleWithArgs         data.Method
	move                         data.Method
	clusterMyShardID             data.Method
	objectEncoding               data.Method
	clientUnblockWithError       data.Method
	lSet                         data.Method
	vAddWithArgs                 data.Method
	geoDist                      data.Method
	jSONStrAppend                data.Method
	objectIdleTime               data.Method
	fTCreate                     data.Method
	jSONSet                      data.Method
	geoRadiusByMember            data.Method
	tSDecrBy                     data.Method
	topKReserveWithOptions       data.Method
	bitOpXor                     data.Method
	slowLogGet                   data.Method
	setRange                     data.Method
	bFInfo                       data.Method
	sPop                         data.Method
	topKReserve                  data.Method
	functionFlushAsync           data.Method
	bZMPop                       data.Method
	getSet                       data.Method
	fTAlter                      data.Method
	jSONDebugMemory              data.Method
	sortRO                       data.Method
	jSONMSet                     data.Method
	cFAddNX                      data.Method
	len                          data.Method
	lRange                       data.Method
	geoAdd                       data.Method
	sRandMemberN                 data.Method
	randomKey                    data.Method
	jSONStrLen                   data.Method
	clusterResetHard             data.Method
	jSONNumIncrBy                data.Method
	setEx                        data.Method
	sRandMember                  data.Method
	zDiffStore                   data.Method
	hExists                      data.Method
	fTSynDump                    data.Method
	aCLLog                       data.Method
	decrBy                       data.Method
	bitOpAndOr                   data.Method
	functionStats                data.Method
	fTAggregateWithArgs          data.Method
	getBit                       data.Method
	clientInfo                   data.Method
	functionFlush                data.Method
	fTConfigSet                  data.Method
	xTrimMinID                   data.Method
	zRevRankWithScore            data.Method
	tSMRange                     data.Method
	bitOpDiff                    data.Method
	append                       data.Method
	rPopCount                    data.Method
	sPublish                     data.Method
	fTExplain                    data.Method
	tSRangeWithArgs              data.Method
	hMSet                        data.Method
	topKIncrBy                   data.Method
	_select                      data.Method
	zInterWithScores             data.Method
	sInter                       data.Method
	shutdownNoSave               data.Method
	clusterSlots                 data.Method
	readWrite                    data.Method
	xClaim                       data.Method
	lInsert                      data.Method
	_type                        data.Method
	clusterAddSlots              data.Method
	hSetEX                       data.Method
	clusterSlaves                data.Method
	cMSInitByProb                data.Method
	sortInterfaces               data.Method
	rename                       data.Method
	hScanNoValues                data.Method
	publish                      data.Method
	info                         data.Method
	vRandMemberCount             data.Method
	tDigestCreateWithCompression data.Method
	sMembersMap                  data.Method
	tSAlter                      data.Method
	exists                       data.Method
	zRevRange                    data.Method
	clusterMeet                  data.Method
	decr                         data.Method
	sDiffStore                   data.Method
	clusterShards                data.Method
	bFInfoFilters                data.Method
	expireAt                     data.Method
	lPop                         data.Method
	xGroupDestroy                data.Method
	bZPopMax                     data.Method
	getDel                       data.Method
	fTAliasDel                   data.Method
	tSGetWithArgs                data.Method
	tSCreate                     data.Method
	jSONToggle                   data.Method
	getEx                        data.Method
	commandGetKeys               data.Method
	expireLT                     data.Method
	pExpireTime                  data.Method
	aCLLogReset                  data.Method
	cMSInitByDim                 data.Method
	hExpireWithArgs              data.Method
	aCLCat                       data.Method
	sortStore                    data.Method
	sMIsMember                   data.Method
	fTSearch                     data.Method
	process                      data.Method
	topKCount                    data.Method
	scriptLoad                   data.Method
	cFDel                        data.Method
	xLen                         data.Method
	keys                         data.Method
	evalShaRO                    data.Method
	time                         data.Method
	zRank                        data.Method
	mGet                         data.Method
	dBSize                       data.Method
	zMScore                      data.Method
	topKListWithCount            data.Method
	clientUnpause                data.Method
	bitPosSpan                   data.Method
	tDigestMin                   data.Method
	jSONMerge                    data.Method
	pFCount                      data.Method
	cMSMerge                     data.Method
	bFMExists                    data.Method
	zAddNX                       data.Method
	pExpire                      data.Method
	hExpireTime                  data.Method
	fTTagVals                    data.Method
	zDiffWithScores              data.Method
	cFInsertNX                   data.Method
	vSetAttr                     data.Method
	sPopN                        data.Method
	rPush                        data.Method
	lRem                         data.Method
	sInterCard                   data.Method
	vSimWithArgs                 data.Method
	cFReserveMaxIterations       data.Method
	tSDeleteRule                 data.Method
	swapDB                       data.Method
	hKeys                        data.Method
	objectRefCount               data.Method
	clientGetName                data.Method
	xAutoClaim                   data.Method
	fTSearchWithArgs             data.Method
	tSMAdd                       data.Method
	hSet                         data.Method
	tSMGetWithArgs               data.Method
	zRangeWithScores             data.Method
	jSONArrLen                   data.Method
	flushDB                      data.Method
	zPopMin                      data.Method
	tDigestCreate                data.Method
	functionLoad                 data.Method
	clusterReplicate             data.Method
	fTDictDel                    data.Method
	configGet                    data.Method
	cFCount                      data.Method
	zMPop                        data.Method
	tDigestAdd                   data.Method
	sDiff                        data.Method
	clusterForget                data.Method
	sScan                        data.Method
	expireNX                     data.Method
	aCLDryRun                    data.Method
	authACL                      data.Method
	bFInfoExpansion              data.Method
	hStrLen                      data.Method
	zAddXX                       data.Method
	clusterFailover              data.Method
	zRangeByScoreWithScores      data.Method
	jSONGet                      data.Method
	tDigestRank                  data.Method
	debugObject                  data.Method
	jSONType                     data.Method
	vRem                         data.Method
	bFInsert                     data.Method
	geoSearchLocation            data.Method
	jSONObjKeys                  data.Method
	pubSubNumPat                 data.Method
	cFScanDump                   data.Method
	bitOpOr                      data.Method
	aCLSetUser                   data.Method
	tSMRevRange                  data.Method
	lPosCount                    data.Method
	scriptKill                   data.Method
	aCLList                      data.Method
	clientPause                  data.Method
	xRevRangeN                   data.Method
	lCS                          data.Method
	fTSpellCheckWithArgs         data.Method
	bFScanDump                   data.Method
	hExpireAtWithArgs            data.Method
	jSONArrTrimWithArgs          data.Method
	commandGetKeysAndFlags       data.Method
	clusterGetKeysInSlot         data.Method
	vAdd                         data.Method
	xClaimJustID                 data.Method
	vEmb                         data.Method
	flushAll                     data.Method
	jSONMSetArgs                 data.Method
	tSDel                        data.Method
	hPExpireWithArgs             data.Method
	cMSIncrBy                    data.Method
	clusterInfo                  data.Method
	mSetNX                       data.Method
	tDigestByRevRank             data.Method
	sUnion                       data.Method
	geoRadius                    data.Method
	pTTL                         data.Method
	commandList                  data.Method
	expire                       data.Method
	clusterAddSlotsRange         data.Method
	evalRO                       data.Method
	xTrimMaxLen                  data.Method
	sMembers                     data.Method
	get                          data.Method
	eval                         data.Method
	cFReserveBucketSize          data.Method
	lInsertAfter                 data.Method
	vLinksWithScores             data.Method
	getRange                     data.Method
	command                      data.Method
	mSet                         data.Method
	renameNX                     data.Method
	cFLoadChunk                  data.Method
	xInfoStreamFull              data.Method
	dump                         data.Method
	pubSubShardNumSub            data.Method
	scan                         data.Method
	vInfo                        data.Method
	clientKillByFilter           data.Method
	zRevRangeByScore             data.Method
	hIncrBy                      data.Method
	pipeline                     data.Method
	topKQuery                    data.Method
	xAck                         data.Method
	persist                      data.Method
	bLMove                       data.Method
	bFInfoSize                   data.Method
	lMPop                        data.Method
	tDigestTrimmedMean           data.Method
	restoreReplace               data.Method
	bFInfoCapacity               data.Method
	hVals                        data.Method
	lastSave                     data.Method
	xGroupCreateMkStream         data.Method
	clusterDelSlotsRange         data.Method
	zAddArgs                     data.Method
	tSAdd                        data.Method
	zScore                       data.Method
	bitField                     data.Method
	fCall                        data.Method
	jSONForget                   data.Method
	tSAddWithArgs                data.Method
	geoSearchStore               data.Method
	bitPos                       data.Method
	lTrim                        data.Method
	incrBy                       data.Method
	sIsMember                    data.Method
	vClearAttributes             data.Method
	tSRevRangeWithArgs           data.Method
	hRandFieldWithValues         data.Method
	vGetAttr                     data.Method
	jSONMGet                     data.Method
	hIncrByFloat                 data.Method
	hDel                         data.Method
	zInterCard                   data.Method
	tSQueryIndex                 data.Method
	pExpireAt                    data.Method
	pubSubNumSub                 data.Method
	bRPopLPush                   data.Method
	clusterCountFailureReports   data.Method
	jSONArrAppend                data.Method
	bgSave                       data.Method
	bFReserveNonScaling          data.Method
	readOnly                     data.Method
	hRandField                   data.Method
	hMGet                        data.Method
	cFExists                     data.Method
	zScan                        data.Method
	bLMPop                       data.Method
	bFAdd                        data.Method
	txPipelined                  data.Method
	tSIncrBy                     data.Method
	tSCreateRule                 data.Method
	bFCard                       data.Method
	cFInsert                     data.Method
	vSim                         data.Method
	lPushX                       data.Method
	xRange                       data.Method
	xDelEx                       data.Method
	geoRadiusByMemberStore       data.Method
	fTConfigGet                  data.Method
	cFInfo                       data.Method
	zLexCount                    data.Method
	shutdown                     data.Method
	zRangeByScore                data.Method
	zUnionWithScores             data.Method
	hSetEXWithArgs               data.Method
	functionKill                 data.Method
	aCLDelUser                   data.Method
	save                         data.Method
	pubSubChannels               data.Method
	slaveOf                      data.Method
	zRevRangeByScoreWithScores   data.Method
	clientList                   data.Method
	zCard                        data.Method
	hPExpireAtWithArgs           data.Method
	fTCursorDel                  data.Method
	clusterMyID                  data.Method
	vCard                        data.Method
	migrate                      data.Method
	xTrimMinIDApprox             data.Method
	bFReserveExpansion           data.Method
	hGetEXWithArgs               data.Method
	evalSha                      data.Method
	tSInfo                       data.Method
	tDigestInfo                  data.Method
	xReadGroup                   data.Method
	zDiff                        data.Method
	lPos                         data.Method
	topKAdd                      data.Method
	configRewrite                data.Method
	cMSQuery                     data.Method
	fT_List                      data.Method
	strLen                       data.Method
	bitFieldRO                   data.Method
	scriptExists                 data.Method
	jSONGetWithArgs              data.Method
	functionRestore              data.Method
	xTrimMaxLenApproxMode        data.Method
	flushDBAsync                 data.Method
	hLen                         data.Method
	cMSMergeWithWeight           data.Method
	clusterCountKeysInSlot       data.Method
	clusterKeySlot               data.Method
	xRevRange                    data.Method
	echo                         data.Method
	xGroupCreate                 data.Method
	geoSearch                    data.Method
	configSet                    data.Method
	jSONSetMode                  data.Method
	tSIncrByWithArgs             data.Method
	xInfoStream                  data.Method
	xAckDel                      data.Method
	tTL                          data.Method
	zAddLT                       data.Method
	tSRevRange                   data.Method
	fTDropIndexWithArgs          data.Method
	hPExpire                     data.Method
	jSONClear                    data.Method
	functionLoadReplace          data.Method
	xGroupDelConsumer            data.Method
	geoHash                      data.Method
	bFMAdd                       data.Method
	hGetDel                      data.Method
	jSONArrPop                   data.Method
	bitOpNot                     data.Method
	clusterNodes                 data.Method
	sRem                         data.Method
	xTrimMinIDApproxMode         data.Method
	zAddGT                       data.Method
	tSGet                        data.Method
	xDel                         data.Method
	hPersist                     data.Method
	xAutoClaimJustID             data.Method
	vRandMember                  data.Method
	clusterDelSlots              data.Method
	fTExplainWithArgs            data.Method
	copy                         data.Method
	tSRange                      data.Method
	fTAliasAdd                   data.Method
	fTAliasUpdate                data.Method
	hPExpireAt                   data.Method
	xPendingExt                  data.Method
	setNX                        data.Method
	incrByFloat                  data.Method
	xTrimMaxLenMode              data.Method
	fTSynUpdateWithArgs          data.Method
	zAdd                         data.Method
	setXX                        data.Method
	touch                        data.Method
	xRead                        data.Method
	xInfoConsumers               data.Method
	bFLoadChunk                  data.Method
	vSimWithArgsWithScores       data.Method
	zRem                         data.Method
	bZPopMin                     data.Method
	del                          data.Method
	geoPos                       data.Method
	xInfoGroups                  data.Method
	zRemRangeByScore             data.Method
	bitOpOne                     data.Method
	xGroupSetID                  data.Method
	zAddArgsIncr                 data.Method
	jSONDel                      data.Method
	do                           data.Method
	shutdownSave                 data.Method
	tDigestQuantile              data.Method
	fTDropIndex                  data.Method
	hScan                        data.Method
	tDigestMax                   data.Method
	jSONObjLen                   data.Method
	hExpire                      data.Method
	rPopLPush                    data.Method
	zRangeArgs                   data.Method
	fTSpellCheck                 data.Method
	fTAggregate                  data.Method
	lInsertBefore                data.Method
	sort                         data.Method
	zRevRangeByLex               data.Method
	cFMExists                    data.Method
	zRandMemberWithScores        data.Method
	pubSubShardChannels          data.Method
	lIndex                       data.Method
	rPop                         data.Method
	zInterStore                  data.Method
	pFMerge                      data.Method
	hSetNX                       data.Method
	bgRewriteAOF                 data.Method
	vDim                         data.Method
	bFInfoArg                    data.Method
	xReadStreams                 data.Method
	tDigestReset                 data.Method
	clientUnblock                data.Method
	exec                         data.Method
	hGetAll                      data.Method
	zRange                       data.Method
	bRPop                        data.Method
	bFReserve                    data.Method
	memoryUsage                  data.Method
	zInter                       data.Method
	tSMRangeWithArgs             data.Method
	topKList                     data.Method
	tDigestMerge                 data.Method
	zRandMember                  data.Method
	objectFreq                   data.Method
	tSMRevRangeWithArgs          data.Method
	fTDictDump                   data.Method
	clientID                     data.Method
	bLPop                        data.Method
	functionList                 data.Method
	zRankWithScore               data.Method
	lLen                         data.Method
	functionDump                 data.Method
	zCount                       data.Method
	zPopMax                      data.Method
	zRangeByLex                  data.Method
	hGetEX                       data.Method
	fCallRo                      data.Method
	zRangeArgsWithScores         data.Method
	expireGT                     data.Method
	ping                         data.Method
	hPExpireTime                 data.Method
	scriptFlush                  data.Method
}

func (s *PipelinerClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewPipelinerClassFrom(nil), ctx.CreateBaseContext()), nil
}

func (s *PipelinerClass) GetName() string         { return "redis\\Pipeliner" }
func (s *PipelinerClass) GetExtend() *string      { return nil }
func (s *PipelinerClass) GetImplements() []string { return nil }
func (s *PipelinerClass) AsString() string        { return "Pipeliner{}" }
func (s *PipelinerClass) GetSource() any          { return s.source }
func (s *PipelinerClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "scriptKill":
		return s.scriptKill, true
	case "vDim":
		return s.vDim, true
	case "sUnion":
		return s.sUnion, true
	case "tSDecrBy":
		return s.tSDecrBy, true
	case "flushAll":
		return s.flushAll, true
	case "fTAlter":
		return s.fTAlter, true
	case "clusterShards":
		return s.clusterShards, true
	case "aCLDelUser":
		return s.aCLDelUser, true
	case "cFReserveMaxIterations":
		return s.cFReserveMaxIterations, true
	case "vEmb":
		return s.vEmb, true
	case "zInterCard":
		return s.zInterCard, true
	case "hTTL":
		return s.hTTL, true
	case "configSet":
		return s.configSet, true
	case "fTSearchWithArgs":
		return s.fTSearchWithArgs, true
	case "bitOpAnd":
		return s.bitOpAnd, true
	case "clusterNodes":
		return s.clusterNodes, true
	case "lPopCount":
		return s.lPopCount, true
	case "sInter":
		return s.sInter, true
	case "persist":
		return s.persist, true
	case "del":
		return s.del, true
	case "sInterStore":
		return s.sInterStore, true
	case "hExpireAt":
		return s.hExpireAt, true
	case "debugObject":
		return s.debugObject, true
	case "objectRefCount":
		return s.objectRefCount, true
	case "keys":
		return s.keys, true
	case "aCLList":
		return s.aCLList, true
	case "commandGetKeysAndFlags":
		return s.commandGetKeysAndFlags, true
	case "decrBy":
		return s.decrBy, true
	case "aCLDryRun":
		return s.aCLDryRun, true
	case "sDiffStore":
		return s.sDiffStore, true
	case "zLexCount":
		return s.zLexCount, true
	case "zAdd":
		return s.zAdd, true
	case "zAddLT":
		return s.zAddLT, true
	case "flushDBAsync":
		return s.flushDBAsync, true
	case "xInfoConsumers":
		return s.xInfoConsumers, true
	case "hExpireTime":
		return s.hExpireTime, true
	case "hPExpireWithArgs":
		return s.hPExpireWithArgs, true
	case "lPushX":
		return s.lPushX, true
	case "sInterCard":
		return s.sInterCard, true
	case "bitPosSpan":
		return s.bitPosSpan, true
	case "tSDecrByWithArgs":
		return s.tSDecrByWithArgs, true
	case "tTL":
		return s.tTL, true
	case "zRevRank":
		return s.zRevRank, true
	case "restore":
		return s.restore, true
	case "vSimWithScores":
		return s.vSimWithScores, true
	case "expireTime":
		return s.expireTime, true
	case "scriptLoad":
		return s.scriptLoad, true
	case "hLen":
		return s.hLen, true
	case "jSONGet":
		return s.jSONGet, true
	case "zRange":
		return s.zRange, true
	case "sCard":
		return s.sCard, true
	case "setArgs":
		return s.setArgs, true
	case "geoDist":
		return s.geoDist, true
	case "hPTTL":
		return s.hPTTL, true
	case "jSONArrIndexWithArgs":
		return s.jSONArrIndexWithArgs, true
	case "move":
		return s.move, true
	case "rPop":
		return s.rPop, true
	case "clusterDelSlots":
		return s.clusterDelSlots, true
	case "zRangeByLex":
		return s.zRangeByLex, true
	case "zRangeStore":
		return s.zRangeStore, true
	case "rPopLPush":
		return s.rPopLPush, true
	case "hGetEX":
		return s.hGetEX, true
	case "hPExpireAtWithArgs":
		return s.hPExpireAtWithArgs, true
	case "tDigestInfo":
		return s.tDigestInfo, true
	case "bFMAdd":
		return s.bFMAdd, true
	case "getEx":
		return s.getEx, true
	case "cFAdd":
		return s.cFAdd, true
	case "zRevRangeByLex":
		return s.zRevRangeByLex, true
	case "vSimWithArgs":
		return s.vSimWithArgs, true
	case "clusterAddSlotsRange":
		return s.clusterAddSlotsRange, true
	case "tSIncrByWithArgs":
		return s.tSIncrByWithArgs, true
	case "bFInsert":
		return s.bFInsert, true
	case "pubSubNumSub":
		return s.pubSubNumSub, true
	case "vLinksWithScores":
		return s.vLinksWithScores, true
	case "cMSInitByDim":
		return s.cMSInitByDim, true
	case "sort":
		return s.sort, true
	case "clusterDelSlotsRange":
		return s.clusterDelSlotsRange, true
	case "clusterLinks":
		return s.clusterLinks, true
	case "topKReserveWithOptions":
		return s.topKReserveWithOptions, true
	case "cFReserve":
		return s.cFReserve, true
	case "clusterInfo":
		return s.clusterInfo, true
	case "cMSQuery":
		return s.cMSQuery, true
	case "hSetEXWithArgs":
		return s.hSetEXWithArgs, true
	case "jSONObjKeys":
		return s.jSONObjKeys, true
	case "mGet":
		return s.mGet, true
	case "incrByFloat":
		return s.incrByFloat, true
	case "functionLoadReplace":
		return s.functionLoadReplace, true
	case "tSInfoWithArgs":
		return s.tSInfoWithArgs, true
	case "bitCount":
		return s.bitCount, true
	case "bRPop":
		return s.bRPop, true
	case "vClearAttributes":
		return s.vClearAttributes, true
	case "xAck":
		return s.xAck, true
	case "getSet":
		return s.getSet, true
	case "jSONClear":
		return s.jSONClear, true
	case "lPos":
		return s.lPos, true
	case "vGetAttr":
		return s.vGetAttr, true
	case "len":
		return s.len, true
	case "xGroupCreateConsumer":
		return s.xGroupCreateConsumer, true
	case "bFInfoSize":
		return s.bFInfoSize, true
	case "bFScanDump":
		return s.bFScanDump, true
	case "exec":
		return s.exec, true
	case "cMSInitByProb":
		return s.cMSInitByProb, true
	case "fTExplain":
		return s.fTExplain, true
	case "clientKillByFilter":
		return s.clientKillByFilter, true
	case "xDelEx":
		return s.xDelEx, true
	case "bitPos":
		return s.bitPos, true
	case "clusterMyID":
		return s.clusterMyID, true
	case "pFCount":
		return s.pFCount, true
	case "eval":
		return s.eval, true
	case "zDiff":
		return s.zDiff, true
	case "clientSetName":
		return s.clientSetName, true
	case "xInfoStream":
		return s.xInfoStream, true
	case "slaveOf":
		return s.slaveOf, true
	case "jSONArrAppend":
		return s.jSONArrAppend, true
	case "sPop":
		return s.sPop, true
	case "shutdownNoSave":
		return s.shutdownNoSave, true
	case "hPExpireAt":
		return s.hPExpireAt, true
	case "vSim":
		return s.vSim, true
	case "zRevRangeByScoreWithScores":
		return s.zRevRangeByScoreWithScores, true
	case "topKReserve":
		return s.topKReserve, true
	case "aCLSetUser":
		return s.aCLSetUser, true
	case "configResetStat":
		return s.configResetStat, true
	case "lMPop":
		return s.lMPop, true
	case "cFInsertNX":
		return s.cFInsertNX, true
	case "fTAliasAdd":
		return s.fTAliasAdd, true
	case "set":
		return s.set, true
	case "fTSpellCheckWithArgs":
		return s.fTSpellCheckWithArgs, true
	case "tSCreate":
		return s.tSCreate, true
	case "zRangeByScoreWithScores":
		return s.zRangeByScoreWithScores, true
	case "tSQueryIndex":
		return s.tSQueryIndex, true
	case "xGroupDelConsumer":
		return s.xGroupDelConsumer, true
	case "sMembersMap":
		return s.sMembersMap, true
	case "setXX":
		return s.setXX, true
	case "topKList":
		return s.topKList, true
	case "jSONMSet":
		return s.jSONMSet, true
	case "bitOpAndOr":
		return s.bitOpAndOr, true
	case "cFLoadChunk":
		return s.cFLoadChunk, true
	case "tDigestByRevRank":
		return s.tDigestByRevRank, true
	case "fTDropIndex":
		return s.fTDropIndex, true
	case "zCard":
		return s.zCard, true
	case "evalShaRO":
		return s.evalShaRO, true
	case "authACL":
		return s.authACL, true
	case "xTrimMinIDApproxMode":
		return s.xTrimMinIDApproxMode, true
	case "bFExists":
		return s.bFExists, true
	case "setBit":
		return s.setBit, true
	case "zInter":
		return s.zInter, true
	case "objectFreq":
		return s.objectFreq, true
	case "pipeline":
		return s.pipeline, true
	case "readOnly":
		return s.readOnly, true
	case "xRevRangeN":
		return s.xRevRangeN, true
	case "fTSynDump":
		return s.fTSynDump, true
	case "bitOpDiff":
		return s.bitOpDiff, true
	case "fTAliasDel":
		return s.fTAliasDel, true
	case "zRank":
		return s.zRank, true
	case "sMove":
		return s.sMove, true
	case "hPersist":
		return s.hPersist, true
	case "readWrite":
		return s.readWrite, true
	case "echo":
		return s.echo, true
	case "jSONArrLen":
		return s.jSONArrLen, true
	case "jSONArrPop":
		return s.jSONArrPop, true
	case "xTrimMinIDApprox":
		return s.xTrimMinIDApprox, true
	case "geoHash":
		return s.geoHash, true
	case "tDigestCreateWithCompression":
		return s.tDigestCreateWithCompression, true
	case "zAddNX":
		return s.zAddNX, true
	case "zAddXX":
		return s.zAddXX, true
	case "cMSIncrBy":
		return s.cMSIncrBy, true
	case "zRemRangeByRank":
		return s.zRemRangeByRank, true
	case "hGetAll":
		return s.hGetAll, true
	case "cFAddNX":
		return s.cFAddNX, true
	case "configRewrite":
		return s.configRewrite, true
	case "jSONGetWithArgs":
		return s.jSONGetWithArgs, true
	case "tDigestQuantile":
		return s.tDigestQuantile, true
	case "cFExists":
		return s.cFExists, true
	case "tDigestMax":
		return s.tDigestMax, true
	case "topKCount":
		return s.topKCount, true
	case "geoSearch":
		return s.geoSearch, true
	case "fTExplainWithArgs":
		return s.fTExplainWithArgs, true
	case "hExpire":
		return s.hExpire, true
	case "lastSave":
		return s.lastSave, true
	case "expireXX":
		return s.expireXX, true
	case "bLMPop":
		return s.bLMPop, true
	case "tSRange":
		return s.tSRange, true
	case "vAddWithArgs":
		return s.vAddWithArgs, true
	case "vLinks":
		return s.vLinks, true
	case "bRPopLPush":
		return s.bRPopLPush, true
	case "zCount":
		return s.zCount, true
	case "fTDropIndexWithArgs":
		return s.fTDropIndexWithArgs, true
	case "evalRO":
		return s.evalRO, true
	case "jSONType":
		return s.jSONType, true
	case "expireAt":
		return s.expireAt, true
	case "txPipelined":
		return s.txPipelined, true
	case "xReadGroup":
		return s.xReadGroup, true
	case "bFReserve":
		return s.bFReserve, true
	case "tSMRevRangeWithArgs":
		return s.tSMRevRangeWithArgs, true
	case "save":
		return s.save, true
	case "geoRadius":
		return s.geoRadius, true
	case "zAddArgsIncr":
		return s.zAddArgsIncr, true
	case "swapDB":
		return s.swapDB, true
	case "aCLCat":
		return s.aCLCat, true
	case "fTSpellCheck":
		return s.fTSpellCheck, true
	case "sMembers":
		return s.sMembers, true
	case "tSCreateRuleWithArgs":
		return s.tSCreateRuleWithArgs, true
	case "zUnion":
		return s.zUnion, true
	case "clientInfo":
		return s.clientInfo, true
	case "hGet":
		return s.hGet, true
	case "xTrimMaxLenApprox":
		return s.xTrimMaxLenApprox, true
	case "zDiffWithScores":
		return s.zDiffWithScores, true
	case "bitOpOr":
		return s.bitOpOr, true
	case "flushAllAsync":
		return s.flushAllAsync, true
	case "tSIncrBy":
		return s.tSIncrBy, true
	case "expireGT":
		return s.expireGT, true
	case "setRange":
		return s.setRange, true
	case "incr":
		return s.incr, true
	case "tDigestTrimmedMean":
		return s.tDigestTrimmedMean, true
	case "clusterSaveConfig":
		return s.clusterSaveConfig, true
	case "sUnionStore":
		return s.sUnionStore, true
	case "clusterResetSoft":
		return s.clusterResetSoft, true
	case "hIncrBy":
		return s.hIncrBy, true
	case "tDigestAdd":
		return s.tDigestAdd, true
	case "zAddGT":
		return s.zAddGT, true
	case "zRevRankWithScore":
		return s.zRevRankWithScore, true
	case "hScanNoValues":
		return s.hScanNoValues, true
	case "aCLCatArgs":
		return s.aCLCatArgs, true
	case "hPExpire":
		return s.hPExpire, true
	case "tDigestReset":
		return s.tDigestReset, true
	case "clientUnblock":
		return s.clientUnblock, true
	case "sRem":
		return s.sRem, true
	case "cFDel":
		return s.cFDel, true
	case "pTTL":
		return s.pTTL, true
	case "tDigestCDF":
		return s.tDigestCDF, true
	case "objectEncoding":
		return s.objectEncoding, true
	case "jSONSet":
		return s.jSONSet, true
	case "zRankWithScore":
		return s.zRankWithScore, true
	case "clientGetName":
		return s.clientGetName, true
	case "tSRevRange":
		return s.tSRevRange, true
	case "sPopN":
		return s.sPopN, true
	case "xAckDel":
		return s.xAckDel, true
	case "hRandField":
		return s.hRandField, true
	case "clientSetInfo":
		return s.clientSetInfo, true
	case "sRandMemberN":
		return s.sRandMemberN, true
	case "tDigestMin":
		return s.tDigestMin, true
	case "zMScore":
		return s.zMScore, true
	case "setEx":
		return s.setEx, true
	case "clusterSlots":
		return s.clusterSlots, true
	case "moduleLoadex":
		return s.moduleLoadex, true
	case "jSONArrInsert":
		return s.jSONArrInsert, true
	case "jSONNumIncrBy":
		return s.jSONNumIncrBy, true
	case "clusterMeet":
		return s.clusterMeet, true
	case "touch":
		return s.touch, true
	case "clientList":
		return s.clientList, true
	case "functionStats":
		return s.functionStats, true
	case "xLen":
		return s.xLen, true
	case "zAddArgs":
		return s.zAddArgs, true
	case "jSONSetMode":
		return s.jSONSetMode, true
	case "hExpireAtWithArgs":
		return s.hExpireAtWithArgs, true
	case "fCallRo":
		return s.fCallRo, true
	case "bgSave":
		return s.bgSave, true
	case "lIndex":
		return s.lIndex, true
	case "tSDel":
		return s.tSDel, true
	case "hMGet":
		return s.hMGet, true
	case "functionDelete":
		return s.functionDelete, true
	case "fTAggregateWithArgs":
		return s.fTAggregateWithArgs, true
	case "expireLT":
		return s.expireLT, true
	case "zPopMax":
		return s.zPopMax, true
	case "pubSubShardNumSub":
		return s.pubSubShardNumSub, true
	case "lInsertBefore":
		return s.lInsertBefore, true
	case "sAdd":
		return s.sAdd, true
	case "zRemRangeByLex":
		return s.zRemRangeByLex, true
	case "pExpire":
		return s.pExpire, true
	case "getRange":
		return s.getRange, true
	case "functionFlushAsync":
		return s.functionFlushAsync, true
	case "randomKey":
		return s.randomKey, true
	case "pExpireAt":
		return s.pExpireAt, true
	case "cFInsert":
		return s.cFInsert, true
	case "functionKill":
		return s.functionKill, true
	case "jSONArrIndex":
		return s.jSONArrIndex, true
	case "zRevRangeByScore":
		return s.zRevRangeByScore, true
	case "hExists":
		return s.hExists, true
	case "zRem":
		return s.zRem, true
	case "commandList":
		return s.commandList, true
	case "sortInterfaces":
		return s.sortInterfaces, true
	case "fTCreate":
		return s.fTCreate, true
	case "commandGetKeys":
		return s.commandGetKeys, true
	case "xInfoGroups":
		return s.xInfoGroups, true
	case "sortStore":
		return s.sortStore, true
	case "cFInfo":
		return s.cFInfo, true
	case "type":
		return s._type, true
	case "vSimWithArgsWithScores":
		return s.vSimWithArgsWithScores, true
	case "bLPop":
		return s.bLPop, true
	case "do":
		return s.do, true
	case "zMPop":
		return s.zMPop, true
	case "lPosCount":
		return s.lPosCount, true
	case "zUnionWithScores":
		return s.zUnionWithScores, true
	case "xPendingExt":
		return s.xPendingExt, true
	case "lInsert":
		return s.lInsert, true
	case "bitOpDiff1":
		return s.bitOpDiff1, true
	case "bitOpNot":
		return s.bitOpNot, true
	case "flushDB":
		return s.flushDB, true
	case "xClaim":
		return s.xClaim, true
	case "clusterResetHard":
		return s.clusterResetHard, true
	case "hMSet":
		return s.hMSet, true
	case "clusterKeySlot":
		return s.clusterKeySlot, true
	case "vAdd":
		return s.vAdd, true
	case "fTSynUpdate":
		return s.fTSynUpdate, true
	case "sMIsMember":
		return s.sMIsMember, true
	case "tSGetWithArgs":
		return s.tSGetWithArgs, true
	case "pubSubNumPat":
		return s.pubSubNumPat, true
	case "fTDictDel":
		return s.fTDictDel, true
	case "zRandMemberWithScores":
		return s.zRandMemberWithScores, true
	case "hDel":
		return s.hDel, true
	case "copy":
		return s.copy, true
	case "unlink":
		return s.unlink, true
	case "fTCursorRead":
		return s.fTCursorRead, true
	case "bitFieldRO":
		return s.bitFieldRO, true
	case "tSGet":
		return s.tSGet, true
	case "hGetEXWithArgs":
		return s.hGetEXWithArgs, true
	case "restoreReplace":
		return s.restoreReplace, true
	case "zRevRange":
		return s.zRevRange, true
	case "topKInfo":
		return s.topKInfo, true
	case "xReadStreams":
		return s.xReadStreams, true
	case "lInsertAfter":
		return s.lInsertAfter, true
	case "zRemRangeByScore":
		return s.zRemRangeByScore, true
	case "fTDictAdd":
		return s.fTDictAdd, true
	case "cMSInfo":
		return s.cMSInfo, true
	case "tSCreateRule":
		return s.tSCreateRule, true
	case "migrate":
		return s.migrate, true
	case "xAutoClaim":
		return s.xAutoClaim, true
	case "jSONStrLen":
		return s.jSONStrLen, true
	case "tSRangeWithArgs":
		return s.tSRangeWithArgs, true
	case "tDigestRevRank":
		return s.tDigestRevRank, true
	case "vRandMember":
		return s.vRandMember, true
	case "lPush":
		return s.lPush, true
	case "pipelined":
		return s.pipelined, true
	case "hSetEX":
		return s.hSetEX, true
	case "tSCreateWithArgs":
		return s.tSCreateWithArgs, true
	case "tDigestByRank":
		return s.tDigestByRank, true
	case "sDiff":
		return s.sDiff, true
	case "renameNX":
		return s.renameNX, true
	case "lLen":
		return s.lLen, true
	case "functionLoad":
		return s.functionLoad, true
	case "xDel":
		return s.xDel, true
	case "hRandFieldWithValues":
		return s.hRandFieldWithValues, true
	case "rPushX":
		return s.rPushX, true
	case "hStrLen":
		return s.hStrLen, true
	case "clusterGetKeysInSlot":
		return s.clusterGetKeysInSlot, true
	case "incrBy":
		return s.incrBy, true
	case "topKAdd":
		return s.topKAdd, true
	case "zRandMember":
		return s.zRandMember, true
	case "zRangeArgs":
		return s.zRangeArgs, true
	case "bFReserveNonScaling":
		return s.bFReserveNonScaling, true
	case "xRevRange":
		return s.xRevRange, true
	case "zRangeArgsWithScores":
		return s.zRangeArgsWithScores, true
	case "fTConfigSet":
		return s.fTConfigSet, true
	case "fCall":
		return s.fCall, true
	case "hIncrByFloat":
		return s.hIncrByFloat, true
	case "hSetNX":
		return s.hSetNX, true
	case "tSRevRangeWithArgs":
		return s.tSRevRangeWithArgs, true
	case "functionRestore":
		return s.functionRestore, true
	case "clusterSlaves":
		return s.clusterSlaves, true
	case "mSetNX":
		return s.mSetNX, true
	case "topKIncrBy":
		return s.topKIncrBy, true
	case "cFCount":
		return s.cFCount, true
	case "xTrimMinID":
		return s.xTrimMinID, true
	case "tDigestMerge":
		return s.tDigestMerge, true
	case "geoSearchStore":
		return s.geoSearchStore, true
	case "jSONMerge":
		return s.jSONMerge, true
	case "scriptFlush":
		return s.scriptFlush, true
	case "xClaimJustID":
		return s.xClaimJustID, true
	case "evalSha":
		return s.evalSha, true
	case "xGroupCreateMkStream":
		return s.xGroupCreateMkStream, true
	case "xAdd":
		return s.xAdd, true
	case "bFMExists":
		return s.bFMExists, true
	case "geoAdd":
		return s.geoAdd, true
	case "xRangeN":
		return s.xRangeN, true
	case "xAutoClaimJustID":
		return s.xAutoClaimJustID, true
	case "lTrim":
		return s.lTrim, true
	case "jSONDebugMemory":
		return s.jSONDebugMemory, true
	case "cFReserveWithArgs":
		return s.cFReserveWithArgs, true
	case "xGroupDestroy":
		return s.xGroupDestroy, true
	case "tSMRangeWithArgs":
		return s.tSMRangeWithArgs, true
	case "fTInfo":
		return s.fTInfo, true
	case "fTDictDump":
		return s.fTDictDump, true
	case "topKListWithCount":
		return s.topKListWithCount, true
	case "fT_List":
		return s.fT_List, true
	case "time":
		return s.time, true
	case "vSetAttr":
		return s.vSetAttr, true
	case "topKQuery":
		return s.topKQuery, true
	case "functionFlush":
		return s.functionFlush, true
	case "get":
		return s.get, true
	case "scan":
		return s.scan, true
	case "cFReserveExpansion":
		return s.cFReserveExpansion, true
	case "hPExpireTime":
		return s.hPExpireTime, true
	case "lSet":
		return s.lSet, true
	case "txPipeline":
		return s.txPipeline, true
	case "zInterStore":
		return s.zInterStore, true
	case "hExpireWithArgs":
		return s.hExpireWithArgs, true
	case "mSet":
		return s.mSet, true
	case "clusterCountKeysInSlot":
		return s.clusterCountKeysInSlot, true
	case "bFInfoCapacity":
		return s.bFInfoCapacity, true
	case "fTSynUpdateWithArgs":
		return s.fTSynUpdateWithArgs, true
	case "jSONMGet":
		return s.jSONMGet, true
	case "ping":
		return s.ping, true
	case "cFScanDump":
		return s.cFScanDump, true
	case "geoRadiusByMember":
		return s.geoRadiusByMember, true
	case "dump":
		return s.dump, true
	case "jSONArrTrimWithArgs":
		return s.jSONArrTrimWithArgs, true
	case "lRem":
		return s.lRem, true
	case "fTAliasUpdate":
		return s.fTAliasUpdate, true
	case "configGet":
		return s.configGet, true
	case "fTCursorDel":
		return s.fTCursorDel, true
	case "lPop":
		return s.lPop, true
	case "cFReserveBucketSize":
		return s.cFReserveBucketSize, true
	case "append":
		return s.append, true
	case "vRem":
		return s.vRem, true
	case "zScan":
		return s.zScan, true
	case "bitOpOne":
		return s.bitOpOne, true
	case "zRangeWithScores":
		return s.zRangeWithScores, true
	case "memoryUsage":
		return s.memoryUsage, true
	case "tSDeleteRule":
		return s.tSDeleteRule, true
	case "tSAddWithArgs":
		return s.tSAddWithArgs, true
	case "bFAdd":
		return s.bFAdd, true
	case "zPopMin":
		return s.zPopMin, true
	case "clientUnpause":
		return s.clientUnpause, true
	case "getBit":
		return s.getBit, true
	case "bZPopMax":
		return s.bZPopMax, true
	case "geoRadiusByMemberStore":
		return s.geoRadiusByMemberStore, true
	case "tSAdd":
		return s.tSAdd, true
	case "bgRewriteAOF":
		return s.bgRewriteAOF, true
	case "shutdown":
		return s.shutdown, true
	case "hScan":
		return s.hScan, true
	case "xTrimMinIDMode":
		return s.xTrimMinIDMode, true
	case "xRead":
		return s.xRead, true
	case "clusterFailover":
		return s.clusterFailover, true
	case "rPopCount":
		return s.rPopCount, true
	case "functionList":
		return s.functionList, true
	case "hVals":
		return s.hVals, true
	case "cFMExists":
		return s.cFMExists, true
	case "tDigestCreate":
		return s.tDigestCreate, true
	case "fTConfigGet":
		return s.fTConfigGet, true
	case "getDel":
		return s.getDel, true
	case "clusterMyShardID":
		return s.clusterMyShardID, true
	case "slowLogGet":
		return s.slowLogGet, true
	case "clusterForget":
		return s.clusterForget, true
	case "bLMove":
		return s.bLMove, true
	case "xTrimMaxLenApproxMode":
		return s.xTrimMaxLenApproxMode, true
	case "bZMPop":
		return s.bZMPop, true
	case "bFInfoExpansion":
		return s.bFInfoExpansion, true
	case "geoSearchLocation":
		return s.geoSearchLocation, true
	case "clientPause":
		return s.clientPause, true
	case "bFLoadChunk":
		return s.bFLoadChunk, true
	case "pFAdd":
		return s.pFAdd, true
	case "tSMRevRange":
		return s.tSMRevRange, true
	case "sortRO":
		return s.sortRO, true
	case "exists":
		return s.exists, true
	case "bZPopMin":
		return s.bZPopMin, true
	case "zUnionStore":
		return s.zUnionStore, true
	case "jSONArrTrim":
		return s.jSONArrTrim, true
	case "clientID":
		return s.clientID, true
	case "bFInfoItems":
		return s.bFInfoItems, true
	case "discard":
		return s.discard, true
	case "objectIdleTime":
		return s.objectIdleTime, true
	case "clusterReplicate":
		return s.clusterReplicate, true
	case "setNX":
		return s.setNX, true
	case "cMSMergeWithWeight":
		return s.cMSMergeWithWeight, true
	case "jSONToggle":
		return s.jSONToggle, true
	case "expire":
		return s.expire, true
	case "expireNX":
		return s.expireNX, true
	case "bFCard":
		return s.bFCard, true
	case "bFInfoArg":
		return s.bFInfoArg, true
	case "hGetDel":
		return s.hGetDel, true
	case "fTSearch":
		return s.fTSearch, true
	case "jSONForget":
		return s.jSONForget, true
	case "rename":
		return s.rename, true
	case "tSMAdd":
		return s.tSMAdd, true
	case "aCLLogReset":
		return s.aCLLogReset, true
	case "functionDump":
		return s.functionDump, true
	case "shutdownSave":
		return s.shutdownSave, true
	case "bFInfoFilters":
		return s.bFInfoFilters, true
	case "scriptExists":
		return s.scriptExists, true
	case "aCLLog":
		return s.aCLLog, true
	case "tSMGet":
		return s.tSMGet, true
	case "bFReserveWithArgs":
		return s.bFReserveWithArgs, true
	case "tDigestRank":
		return s.tDigestRank, true
	case "publish":
		return s.publish, true
	case "sScan":
		return s.sScan, true
	case "tSMRange":
		return s.tSMRange, true
	case "xGroupSetID":
		return s.xGroupSetID, true
	case "vCard":
		return s.vCard, true
	case "zRevRangeWithScores":
		return s.zRevRangeWithScores, true
	case "clusterAddSlots":
		return s.clusterAddSlots, true
	case "bFReserveExpansion":
		return s.bFReserveExpansion, true
	case "pExpireTime":
		return s.pExpireTime, true
	case "select":
		return s._select, true
	case "pubSubShardChannels":
		return s.pubSubShardChannels, true
	case "lMove":
		return s.lMove, true
	case "command":
		return s.command, true
	case "sPublish":
		return s.sPublish, true
	case "sRandMember":
		return s.sRandMember, true
	case "hello":
		return s.hello, true
	case "xTrimMaxLen":
		return s.xTrimMaxLen, true
	case "dBSize":
		return s.dBSize, true
	case "clusterCountFailureReports":
		return s.clusterCountFailureReports, true
	case "zDiffStore":
		return s.zDiffStore, true
	case "decr":
		return s.decr, true
	case "zInterWithScores":
		return s.zInterWithScores, true
	case "jSONStrAppend":
		return s.jSONStrAppend, true
	case "cMSMerge":
		return s.cMSMerge, true
	case "xTrimMaxLenMode":
		return s.xTrimMaxLenMode, true
	case "hSet":
		return s.hSet, true
	case "lCS":
		return s.lCS, true
	case "rPush":
		return s.rPush, true
	case "fTAggregate":
		return s.fTAggregate, true
	case "vInfo":
		return s.vInfo, true
	case "xGroupCreate":
		return s.xGroupCreate, true
	case "geoPos":
		return s.geoPos, true
	case "process":
		return s.process, true
	case "quit":
		return s.quit, true
	case "sIsMember":
		return s.sIsMember, true
	case "geoRadiusStore":
		return s.geoRadiusStore, true
	case "pubSubChannels":
		return s.pubSubChannels, true
	case "bFInfo":
		return s.bFInfo, true
	case "pFMerge":
		return s.pFMerge, true
	case "jSONDel":
		return s.jSONDel, true
	case "clientKill":
		return s.clientKill, true
	case "xPending":
		return s.xPending, true
	case "scanType":
		return s.scanType, true
	case "vRandMemberCount":
		return s.vRandMemberCount, true
	case "zRangeByScore":
		return s.zRangeByScore, true
	case "auth":
		return s.auth, true
	case "tSAlter":
		return s.tSAlter, true
	case "bitOpXor":
		return s.bitOpXor, true
	case "xInfoStreamFull":
		return s.xInfoStreamFull, true
	case "fTTagVals":
		return s.fTTagVals, true
	case "jSONMSetArgs":
		return s.jSONMSetArgs, true
	case "xRange":
		return s.xRange, true
	case "hKeys":
		return s.hKeys, true
	case "clientUnblockWithError":
		return s.clientUnblockWithError, true
	case "zScore":
		return s.zScore, true
	case "strLen":
		return s.strLen, true
	case "lRange":
		return s.lRange, true
	case "tSMGetWithArgs":
		return s.tSMGetWithArgs, true
	case "tSInfo":
		return s.tSInfo, true
	case "jSONObjLen":
		return s.jSONObjLen, true
	case "info":
		return s.info, true
	case "bitField":
		return s.bitField, true
	case "zIncrBy":
		return s.zIncrBy, true
	}
	return nil, false
}

func (s *PipelinerClass) GetMethods() []data.Method {
	return []data.Method{
		s.clientSetName,
		s.topKAdd,
		s.bLPop,
		s.bZPopMax,
		s.hStrLen,
		s.jSONType,
		s.jSONMerge,
		s.fTAliasUpdate,
		s.jSONClear,
		s.clusterAddSlotsRange,
		s.fTCreate,
		s.zRank,
		s.lInsertBefore,
		s.hPExpireAt,
		s.tDigestMin,
		s.fTConfigSet,
		s.hScan,
		s.xGroupCreate,
		s.sort,
		s.command,
		s.process,
		s.xTrimMinIDMode,
		s.zRandMemberWithScores,
		s.bFExists,
		s.vEmb,
		s.lastSave,
		s.xRangeN,
		s.fTExplainWithArgs,
		s.pipelined,
		s.zRevRangeWithScores,
		s.zRevRangeByLex,
		s.dump,
		s.bitFieldRO,
		s.fT_List,
		s.fTConfigGet,
		s.bFInfoCapacity,
		s.hello,
		s.hVals,
		s.bitOpAnd,
		s.debugObject,
		s.topKList,
		s.xTrimMinIDApproxMode,
		s.xGroupDestroy,
		s.clusterInfo,
		s.xAdd,
		s.authACL,
		s.hIncrByFloat,
		s.tDigestMerge,
		s.sMove,
		s.setArgs,
		s.zInter,
		s.clientUnblockWithError,
		s.pExpireTime,
		s.xGroupSetID,
		s.xTrimMinIDApprox,
		s.zDiffWithScores,
		s.tDigestCreateWithCompression,
		s.clusterMeet,
		s.zCount,
		s.tSMRevRange,
		s.fCall,
		s.lPush,
		s.configRewrite,
		s.xLen,
		s.tSDecrByWithArgs,
		s.clusterResetHard,
		s.sDiff,
		s.sMembersMap,
		s.pExpire,
		s.bFReserveExpansion,
		s.lRange,
		s.zDiff,
		s.jSONArrIndex,
		s.fTAggregateWithArgs,
		s.vClearAttributes,
		s.keys,
		s.clientKill,
		s.clusterCountKeysInSlot,
		s.tSDeleteRule,
		s.lPosCount,
		s.zRevRankWithScore,
		s.pFCount,
		s.jSONArrLen,
		s.sRandMemberN,
		s.zRangeArgs,
		s.setRange,
		s.cMSMergeWithWeight,
		s.expire,
		s.readOnly,
		s.jSONStrLen,
		s.xAutoClaimJustID,
		s.scan,
		s.clusterShards,
		s.clusterFailover,
		s.tDigestTrimmedMean,
		s.lRem,
		s.tSMGetWithArgs,
		s.info,
		s.hMGet,
		s.sScan,
		s.xReadStreams,
		s.bFInfo,
		s.expireLT,
		s.xAck,
		s.vRandMemberCount,
		s.evalSha,
		s.clientUnpause,
		s.lInsert,
		s.sPop,
		s.bFReserve,
		s.functionList,
		s.incrBy,
		s.pubSubNumSub,
		s.zUnion,
		s.fTAliasDel,
		s.tSInfo,
		s.jSONArrPop,
		s.functionDump,
		s.vSim,
		s.append,
		s.clientSetInfo,
		s.bitOpDiff1,
		s.bitOpDiff,
		s.jSONToggle,
		s.sInterCard,
		s.tDigestInfo,
		s.xAutoClaim,
		s.xAckDel,
		s.zRangeStore,
		s.restoreReplace,
		s.bFInfoItems,
		s.decr,
		s.zRemRangeByRank,
		s.cMSMerge,
		s.jSONGet,
		s.tSAlter,
		s.len,
		s.scriptExists,
		s.auth,
		s.dBSize,
		s.bitField,
		s.bFLoadChunk,
		s.hGetEX,
		s.cFInfo,
		s.jSONObjLen,
		s.vLinksWithScores,
		s.zRemRangeByScore,
		s.decrBy,
		s.exists,
		s.xPendingExt,
		s.jSONForget,
		s.bgRewriteAOF,
		s.hSetNX,
		s.lPos,
		s.migrate,
		s.save,
		s.bFInfoArg,
		s.zAdd,
		s.flushDBAsync,
		s.rPushX,
		s.setEx,
		s.bZPopMin,
		s.jSONNumIncrBy,
		s.sRandMember,
		s.sCard,
		s.aCLLog,
		s.cFExists,
		s.clusterKeySlot,
		s.get,
		s.zRangeWithScores,
		s.getBit,
		s.geoHash,
		s.vAddWithArgs,
		s.expireTime,
		s.publish,
		s.setXX,
		s.aCLLogReset,
		s.clusterSlots,
		s.expireNX,
		s.zScan,
		s.bFInsert,
		s.clientKillByFilter,
		s.evalShaRO,
		s.topKCount,
		s.mSet,
		s.clusterReplicate,
		s.sMIsMember,
		s.vSetAttr,
		s.sUnion,
		s.geoAdd,
		s.topKListWithCount,
		s.tSCreateRule,
		s.bFMAdd,
		s.zUnionStore,
		s.hDel,
		s.functionDelete,
		s.aCLCatArgs,
		s.set,
		s.sortInterfaces,
		s.geoRadius,
		s.objectIdleTime,
		s.rPop,
		s.xInfoStream,
		s.zRangeByLex,
		s.xRevRangeN,
		s.clusterLinks,
		s.hPExpireAtWithArgs,
		s.lMPop,
		s.hExpireWithArgs,
		s.flushAllAsync,
		s.mSetNX,
		s.vInfo,
		s.geoSearch,
		s.xRange,
		s.move,
		s.jSONArrIndexWithArgs,
		s.configSet,
		s.cFInsertNX,
		s.touch,
		s.zUnionWithScores,
		s.vRem,
		s.bFInfoExpansion,
		s.commandList,
		s.xClaim,
		s.cFReserveBucketSize,
		s.zIncrBy,
		s.functionLoadReplace,
		s.xTrimMaxLenMode,
		s.zAddXX,
		s.lMove,
		s.tSMRevRangeWithArgs,
		s.functionLoad,
		s.fTAlter,
		s.scanType,
		s.cFInsert,
		s.clusterForget,
		s.sPublish,
		s.zInterCard,
		s.hLen,
		s.jSONSetMode,
		s.scriptFlush,
		s.xInfoStreamFull,
		s.fTInfo,
		s.fTTagVals,
		s.lSet,
		s.zRevRangeByScore,
		s.xReadGroup,
		s.cFAdd,
		s.geoSearchLocation,
		s.zMPop,
		s.tSMAdd,
		s.vGetAttr,
		s.fTDropIndex,
		s.fTExplain,
		s.tDigestByRevRank,
		s.tSAddWithArgs,
		s.tDigestCDF,
		s.tDigestMax,
		s.lPushX,
		s.sIsMember,
		s.xTrimMaxLenApproxMode,
		s.tSMRangeWithArgs,
		s.commandGetKeysAndFlags,
		s.fTSynDump,
		s.tSInfoWithArgs,
		s._type,
		s.bLMPop,
		s.bRPopLPush,
		s.sInter,
		s.hExists,
		s.bitCount,
		s.pubSubNumPat,
		s.del,
		s.clientInfo,
		s.flushDB,
		s.hGetEXWithArgs,
		s.tDigestCreate,
		s.copy,
		s.time,
		s.tSCreateWithArgs,
		s.bFCard,
		s.cFLoadChunk,
		s.topKIncrBy,
		s.bitPos,
		s.zRevRank,
		s.tSDel,
		s.swapDB,
		s.shutdownSave,
		s.tDigestRank,
		s.shutdown,
		s.tSAdd,
		s.sortRO,
		s.bitPosSpan,
		s.geoRadiusByMemberStore,
		s.quit,
		s.clusterAddSlots,
		s.tSRevRangeWithArgs,
		s.hIncrBy,
		s.jSONArrTrimWithArgs,
		s.discard,
		s.vSimWithScores,
		s.clientGetName,
		s.hSet,
		s.strLen,
		s.xGroupCreateMkStream,
		s.mGet,
		s.zPopMin,
		s.zAddLT,
		s.cFReserveWithArgs,
		s.pubSubChannels,
		s.aCLDelUser,
		s.aCLSetUser,
		s.xPending,
		s.bLMove,
		s.cFDel,
		s.bitOpAndOr,
		s.zRem,
		s.hExpireTime,
		s.xRead,
		s.xRevRange,
		s.restore,
		s.fTCursorDel,
		s.sRem,
		s.pubSubShardChannels,
		s.persist,
		s.lLen,
		s.jSONSet,
		s.bZMPop,
		s.clusterSaveConfig,
		s.fTDictDel,
		s.topKReserveWithOptions,
		s.randomKey,
		s.jSONObjKeys,
		s.xGroupCreateConsumer,
		s.sDiffStore,
		s.cFReserve,
		s.fTAggregate,
		s.topKQuery,
		s.zRevRangeByScoreWithScores,
		s.zRange,
		s.aCLDryRun,
		s.sMembers,
		s.fTDictAdd,
		s.hGetAll,
		s.hMSet,
		s.fTSpellCheckWithArgs,
		s.evalRO,
		s.geoSearchStore,
		s.echo,
		s.bFInfoSize,
		s.clusterCountFailureReports,
		s.sAdd,
		s.fTDictDump,
		s.cMSInitByProb,
		s.vDim,
		s.slowLogGet,
		s.hRandFieldWithValues,
		s.geoRadiusByMember,
		s.flushAll,
		s.xDelEx,
		s.jSONMSet,
		s.tDigestQuantile,
		s.zRandMember,
		s.zRankWithScore,
		s.cMSInitByDim,
		s.jSONDebugMemory,
		s.functionKill,
		s.tDigestByRank,
		s.vRandMember,
		s.slaveOf,
		s.fTSearch,
		s.expireGT,
		s.jSONGetWithArgs,
		s.geoPos,
		s.tSCreateRuleWithArgs,
		s.vCard,
		s.zScore,
		s.tSRangeWithArgs,
		s.zPopMax,
		s.lInsertAfter,
		s.clusterDelSlots,
		s.sortStore,
		s.hPExpire,
		s.hKeys,
		s.pTTL,
		s.setNX,
		s.configGet,
		s.hGet,
		s.aCLCat,
		s.zDiffStore,
		s.tSMGet,
		s.bFInfoFilters,
		s.zAddGT,
		s.xDel,
		s.scriptKill,
		s.zRevRange,
		s.expireAt,
		s.zCard,
		s.clientList,
		s.lIndex,
		s.bitOpXor,
		s.rPush,
		s.tDigestReset,
		s.moduleLoadex,
		s.jSONMSetArgs,
		s.tSQueryIndex,
		s.fTSpellCheck,
		s.tSMRange,
		s.configResetStat,
		s.incr,
		s.txPipeline,
		s.rPopLPush,
		s.unlink,
		s.pubSubShardNumSub,
		s.fCallRo,
		s.bRPop,
		s.zAddArgsIncr,
		s.xInfoConsumers,
		s.functionFlush,
		s.aCLList,
		s.xClaimJustID,
		s.xTrimMaxLenApprox,
		s.hGetDel,
		s.tSIncrBy,
		s.objectRefCount,
		s.geoRadiusStore,
		s.cMSIncrBy,
		s.lPop,
		s.xInfoGroups,
		s.lTrim,
		s.functionStats,
		s.geoDist,
		s.hExpireAtWithArgs,
		s.xGroupDelConsumer,
		s.bFScanDump,
		s.zAddArgs,
		s.tDigestRevRank,
		s.zRemRangeByLex,
		s.bFReserveNonScaling,
		s.zRangeArgsWithScores,
		s.cFScanDump,
		s._select,
		s.jSONStrAppend,
		s.hScanNoValues,
		s.expireXX,
		s.clusterDelSlotsRange,
		s.zInterWithScores,
		s.ping,
		s.cFAddNX,
		s.clientID,
		s.hPExpireTime,
		s.vLinks,
		s.getDel,
		s.getEx,
		s.cFCount,
		s.jSONMGet,
		s.fTDropIndexWithArgs,
		s.bitOpNot,
		s.scriptLoad,
		s.tSGetWithArgs,
		s.readWrite,
		s.xTrimMaxLen,
		s.clusterSlaves,
		s.pipeline,
		s.hSetEXWithArgs,
		s.cFMExists,
		s.zAddNX,
		s.zRangeByScore,
		s.tSDecrBy,
		s.fTSearchWithArgs,
		s.objectEncoding,
		s.commandGetKeys,
		s.clusterNodes,
		s.sInterStore,
		s.sUnionStore,
		s.cMSInfo,
		s.zRangeByScoreWithScores,
		s.hTTL,
		s.functionFlushAsync,
		s.hPersist,
		s.clusterMyShardID,
		s.jSONArrAppend,
		s.renameNX,
		s.clusterGetKeysInSlot,
		s.pFMerge,
		s.bFReserveWithArgs,
		s.hPExpireWithArgs,
		s.getRange,
		s.hExpire,
		s.sPopN,
		s.hRandField,
		s.clusterResetSoft,
		s.fTCursorRead,
		s.tSRange,
		s.pFAdd,
		s.lPopCount,
		s.setBit,
		s.jSONArrTrim,
		s.getSet,
		s.functionRestore,
		s.tSGet,
		s.vAdd,
		s.cFReserveMaxIterations,
		s.cMSQuery,
		s.hExpireAt,
		s.tSRevRange,
		s.rename,
		s.jSONDel,
		s.zMScore,
		s.tSIncrByWithArgs,
		s.bFMExists,
		s.fTSynUpdate,
		s.zInterStore,
		s.tTL,
		s.exec,
		s.objectFreq,
		s.topKReserve,
		s.pExpireAt,
		s.fTAliasAdd,
		s.bitOpOne,
		s.clientUnblock,
		s.eval,
		s.lCS,
		s.txPipelined,
		s.incrByFloat,
		s.do,
		s.vSimWithArgsWithScores,
		s.hSetEX,
		s.shutdownNoSave,
		s.hPTTL,
		s.clusterMyID,
		s.bitOpOr,
		s.fTSynUpdateWithArgs,
		s.memoryUsage,
		s.topKInfo,
		s.clientPause,
		s.xTrimMinID,
		s.cFReserveExpansion,
		s.zLexCount,
		s.jSONArrInsert,
		s.bgSave,
		s.vSimWithArgs,
		s.rPopCount,
		s.tSCreate,
		s.bFAdd,
		s.tDigestAdd,
	}
}

func (s *PipelinerClass) GetConstruct() data.Method { return nil }

func (s *PipelinerClass) GetProperty(name string) (data.Property, bool) {
	return nil, false
}

func (s *PipelinerClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

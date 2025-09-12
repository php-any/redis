package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewConnClass() data.ClassStmt {
	return &ConnClass{
		source:                       nil,
		evalShaRO:                    &ConnEvalShaROMethod{source: nil},
		fTAggregateWithArgs:          &ConnFTAggregateWithArgsMethod{source: nil},
		fTAlter:                      &ConnFTAlterMethod{source: nil},
		zRevRangeByScoreWithScores:   &ConnZRevRangeByScoreWithScoresMethod{source: nil},
		clusterResetHard:             &ConnClusterResetHardMethod{source: nil},
		clusterSaveConfig:            &ConnClusterSaveConfigMethod{source: nil},
		xInfoGroups:                  &ConnXInfoGroupsMethod{source: nil},
		xRange:                       &ConnXRangeMethod{source: nil},
		sMembers:                     &ConnSMembersMethod{source: nil},
		hPExpireAt:                   &ConnHPExpireAtMethod{source: nil},
		lRem:                         &ConnLRemMethod{source: nil},
		dump:                         &ConnDumpMethod{source: nil},
		incrByFloat:                  &ConnIncrByFloatMethod{source: nil},
		tTL:                          &ConnTTLMethod{source: nil},
		vRandMemberCount:             &ConnVRandMemberCountMethod{source: nil},
		jSONForget:                   &ConnJSONForgetMethod{source: nil},
		zRevRankWithScore:            &ConnZRevRankWithScoreMethod{source: nil},
		zAddGT:                       &ConnZAddGTMethod{source: nil},
		functionKill:                 &ConnFunctionKillMethod{source: nil},
		rename:                       &ConnRenameMethod{source: nil},
		lMove:                        &ConnLMoveMethod{source: nil},
		cMSQuery:                     &ConnCMSQueryMethod{source: nil},
		lLen:                         &ConnLLenMethod{source: nil},
		bitField:                     &ConnBitFieldMethod{source: nil},
		tDigestCreateWithCompression: &ConnTDigestCreateWithCompressionMethod{source: nil},
		sAdd:                         &ConnSAddMethod{source: nil},
		sInterCard:                   &ConnSInterCardMethod{source: nil},
		scriptLoad:                   &ConnScriptLoadMethod{source: nil},
		publish:                      &ConnPublishMethod{source: nil},
		zAddArgs:                     &ConnZAddArgsMethod{source: nil},
		setArgs:                      &ConnSetArgsMethod{source: nil},
		lPos:                         &ConnLPosMethod{source: nil},
		lPop:                         &ConnLPopMethod{source: nil},
		swapDB:                       &ConnSwapDBMethod{source: nil},
		tSIncrByWithArgs:             &ConnTSIncrByWithArgsMethod{source: nil},
		clusterLinks:                 &ConnClusterLinksMethod{source: nil},
		cMSInitByProb:                &ConnCMSInitByProbMethod{source: nil},
		get:                          &ConnGetMethod{source: nil},
		tSMGetWithArgs:               &ConnTSMGetWithArgsMethod{source: nil},
		clusterSlaves:                &ConnClusterSlavesMethod{source: nil},
		sortRO:                       &ConnSortROMethod{source: nil},
		bFInfoFilters:                &ConnBFInfoFiltersMethod{source: nil},
		bFInfoItems:                  &ConnBFInfoItemsMethod{source: nil},
		xDelEx:                       &ConnXDelExMethod{source: nil},
		fTExplainWithArgs:            &ConnFTExplainWithArgsMethod{source: nil},
		expireLT:                     &ConnExpireLTMethod{source: nil},
		tDigestRank:                  &ConnTDigestRankMethod{source: nil},
		lSet:                         &ConnLSetMethod{source: nil},
		waitAOF:                      &ConnWaitAOFMethod{source: nil},
		debugObject:                  &ConnDebugObjectMethod{source: nil},
		evalRO:                       &ConnEvalROMethod{source: nil},
		bitOpNot:                     &ConnBitOpNotMethod{source: nil},
		functionStats:                &ConnFunctionStatsMethod{source: nil},
		setXX:                        &ConnSetXXMethod{source: nil},
		bFExists:                     &ConnBFExistsMethod{source: nil},
		zRange:                       &ConnZRangeMethod{source: nil},
		moduleLoadex:                 &ConnModuleLoadexMethod{source: nil},
		flushAll:                     &ConnFlushAllMethod{source: nil},
		cFAdd:                        &ConnCFAddMethod{source: nil},
		aCLDelUser:                   &ConnACLDelUserMethod{source: nil},
		cFLoadChunk:                  &ConnCFLoadChunkMethod{source: nil},
		tSRangeWithArgs:              &ConnTSRangeWithArgsMethod{source: nil},
		sMIsMember:                   &ConnSMIsMemberMethod{source: nil},
		cMSIncrBy:                    &ConnCMSIncrByMethod{source: nil},
		rPopCount:                    &ConnRPopCountMethod{source: nil},
		zRevRangeWithScores:          &ConnZRevRangeWithScoresMethod{source: nil},
		vSimWithArgs:                 &ConnVSimWithArgsMethod{source: nil},
		move:                         &ConnMoveMethod{source: nil},
		hGetDel:                      &ConnHGetDelMethod{source: nil},
		hSet:                         &ConnHSetMethod{source: nil},
		sUnionStore:                  &ConnSUnionStoreMethod{source: nil},
		zRemRangeByLex:               &ConnZRemRangeByLexMethod{source: nil},
		xTrimMinIDApprox:             &ConnXTrimMinIDApproxMethod{source: nil},
		cFInsertNX:                   &ConnCFInsertNXMethod{source: nil},
		shutdownSave:                 &ConnShutdownSaveMethod{source: nil},
		geoRadiusStore:               &ConnGeoRadiusStoreMethod{source: nil},
		clusterAddSlots:              &ConnClusterAddSlotsMethod{source: nil},
		jSONArrTrimWithArgs:          &ConnJSONArrTrimWithArgsMethod{source: nil},
		zLexCount:                    &ConnZLexCountMethod{source: nil},
		zRem:                         &ConnZRemMethod{source: nil},
		dBSize:                       &ConnDBSizeMethod{source: nil},
		lPushX:                       &ConnLPushXMethod{source: nil},
		quit:                         &ConnQuitMethod{source: nil},
		functionFlush:                &ConnFunctionFlushMethod{source: nil},
		topKCount:                    &ConnTopKCountMethod{source: nil},
		hLen:                         &ConnHLenMethod{source: nil},
		shutdown:                     &ConnShutdownMethod{source: nil},
		fTDictDump:                   &ConnFTDictDumpMethod{source: nil},
		configGet:                    &ConnConfigGetMethod{source: nil},
		hSetNX:                       &ConnHSetNXMethod{source: nil},
		bitOpOne:                     &ConnBitOpOneMethod{source: nil},
		hExpireTime:                  &ConnHExpireTimeMethod{source: nil},
		geoSearchStore:               &ConnGeoSearchStoreMethod{source: nil},
		pFMerge:                      &ConnPFMergeMethod{source: nil},
		cFMExists:                    &ConnCFMExistsMethod{source: nil},
		string:                       &ConnStringMethod{source: nil},
		zRank:                        &ConnZRankMethod{source: nil},
		readWrite:                    &ConnReadWriteMethod{source: nil},
		zRevRange:                    &ConnZRevRangeMethod{source: nil},
		bitCount:                     &ConnBitCountMethod{source: nil},
		vAddWithArgs:                 &ConnVAddWithArgsMethod{source: nil},
		cMSInfo:                      &ConnCMSInfoMethod{source: nil},
		addHook:                      &ConnAddHookMethod{source: nil},
		geoAdd:                       &ConnGeoAddMethod{source: nil},
		commandList:                  &ConnCommandListMethod{source: nil},
		clusterNodes:                 &ConnClusterNodesMethod{source: nil},
		clusterSlots:                 &ConnClusterSlotsMethod{source: nil},
		scan:                         &ConnScanMethod{source: nil},
		hDel:                         &ConnHDelMethod{source: nil},
		zRevRank:                     &ConnZRevRankMethod{source: nil},
		zIncrBy:                      &ConnZIncrByMethod{source: nil},
		_type:                        &ConnTypeMethod{source: nil},
		topKListWithCount:            &ConnTopKListWithCountMethod{source: nil},
		tDigestByRank:                &ConnTDigestByRankMethod{source: nil},
		jSONSetMode:                  &ConnJSONSetModeMethod{source: nil},
		bFReserveNonScaling:          &ConnBFReserveNonScalingMethod{source: nil},
		bFInsert:                     &ConnBFInsertMethod{source: nil},
		fTTagVals:                    &ConnFTTagValsMethod{source: nil},
		objectRefCount:               &ConnObjectRefCountMethod{source: nil},
		sRandMemberN:                 &ConnSRandMemberNMethod{source: nil},
		clusterInfo:                  &ConnClusterInfoMethod{source: nil},
		hPExpireAtWithArgs:           &ConnHPExpireAtWithArgsMethod{source: nil},
		zRemRangeByRank:              &ConnZRemRangeByRankMethod{source: nil},
		tSGetWithArgs:                &ConnTSGetWithArgsMethod{source: nil},
		zMScore:                      &ConnZMScoreMethod{source: nil},
		fTAggregate:                  &ConnFTAggregateMethod{source: nil},
		bFCard:                       &ConnBFCardMethod{source: nil},
		tSAlter:                      &ConnTSAlterMethod{source: nil},
		geoSearch:                    &ConnGeoSearchMethod{source: nil},
		commandGetKeysAndFlags:       &ConnCommandGetKeysAndFlagsMethod{source: nil},
		pipelined:                    &ConnPipelinedMethod{source: nil},
		hPersist:                     &ConnHPersistMethod{source: nil},
		pExpireTime:                  &ConnPExpireTimeMethod{source: nil},
		zAddXX:                       &ConnZAddXXMethod{source: nil},
		sRandMember:                  &ConnSRandMemberMethod{source: nil},
		tDigestMin:                   &ConnTDigestMinMethod{source: nil},
		fTDropIndexWithArgs:          &ConnFTDropIndexWithArgsMethod{source: nil},
		topKIncrBy:                   &ConnTopKIncrByMethod{source: nil},
		xAutoClaim:                   &ConnXAutoClaimMethod{source: nil},
		jSONDel:                      &ConnJSONDelMethod{source: nil},
		fTCursorDel:                  &ConnFTCursorDelMethod{source: nil},
		fTDropIndex:                  &ConnFTDropIndexMethod{source: nil},
		lMPop:                        &ConnLMPopMethod{source: nil},
		jSONMGet:                     &ConnJSONMGetMethod{source: nil},
		cFReserve:                    &ConnCFReserveMethod{source: nil},
		getBit:                       &ConnGetBitMethod{source: nil},
		hTTL:                         &ConnHTTLMethod{source: nil},
		jSONMSet:                     &ConnJSONMSetMethod{source: nil},
		unlink:                       &ConnUnlinkMethod{source: nil},
		mSet:                         &ConnMSetMethod{source: nil},
		tSGet:                        &ConnTSGetMethod{source: nil},
		bitPosSpan:                   &ConnBitPosSpanMethod{source: nil},
		scriptKill:                   &ConnScriptKillMethod{source: nil},
		fTCreate:                     &ConnFTCreateMethod{source: nil},
		mSetNX:                       &ConnMSetNXMethod{source: nil},
		geoDist:                      &ConnGeoDistMethod{source: nil},
		lPopCount:                    &ConnLPopCountMethod{source: nil},
		vEmb:                         &ConnVEmbMethod{source: nil},
		setRange:                     &ConnSetRangeMethod{source: nil},
		xTrimMaxLenMode:              &ConnXTrimMaxLenModeMethod{source: nil},
		fTDictAdd:                    &ConnFTDictAddMethod{source: nil},
		process:                      &ConnProcessMethod{source: nil},
		hMSet:                        &ConnHMSetMethod{source: nil},
		fTSearchWithArgs:             &ConnFTSearchWithArgsMethod{source: nil},
		vLinksWithScores:             &ConnVLinksWithScoresMethod{source: nil},
		bitOpXor:                     &ConnBitOpXorMethod{source: nil},
		hPTTL:                        &ConnHPTTLMethod{source: nil},
		fTConfigGet:                  &ConnFTConfigGetMethod{source: nil},
		setEx:                        &ConnSetExMethod{source: nil},
		xTrimMaxLenApproxMode:        &ConnXTrimMaxLenApproxModeMethod{source: nil},
		fTConfigSet:                  &ConnFTConfigSetMethod{source: nil},
		xTrimMinID:                   &ConnXTrimMinIDMethod{source: nil},
		tSMRevRange:                  &ConnTSMRevRangeMethod{source: nil},
		fTDictDel:                    &ConnFTDictDelMethod{source: nil},
		copy:                         &ConnCopyMethod{source: nil},
		zRangeArgsWithScores:         &ConnZRangeArgsWithScoresMethod{source: nil},
		clientUnblock:                &ConnClientUnblockMethod{source: nil},
		hExpire:                      &ConnHExpireMethod{source: nil},
		pTTL:                         &ConnPTTLMethod{source: nil},
		xReadGroup:                   &ConnXReadGroupMethod{source: nil},
		readOnly:                     &ConnReadOnlyMethod{source: nil},
		tSMRange:                     &ConnTSMRangeMethod{source: nil},
		xTrimMaxLenApprox:            &ConnXTrimMaxLenApproxMethod{source: nil},
		aCLSetUser:                   &ConnACLSetUserMethod{source: nil},
		fTExplainCli:                 &ConnFTExplainCliMethod{source: nil},
		tSRevRange:                   &ConnTSRevRangeMethod{source: nil},
		tSQueryIndex:                 &ConnTSQueryIndexMethod{source: nil},
		incr:                         &ConnIncrMethod{source: nil},
		bFInfoExpansion:              &ConnBFInfoExpansionMethod{source: nil},
		zInter:                       &ConnZInterMethod{source: nil},
		pFAdd:                        &ConnPFAddMethod{source: nil},
		fTSynDump:                    &ConnFTSynDumpMethod{source: nil},
		lTrim:                        &ConnLTrimMethod{source: nil},
		save:                         &ConnSaveMethod{source: nil},
		xRevRange:                    &ConnXRevRangeMethod{source: nil},
		jSONDebugMemory:              &ConnJSONDebugMemoryMethod{source: nil},
		bFLoadChunk:                  &ConnBFLoadChunkMethod{source: nil},
		topKReserve:                  &ConnTopKReserveMethod{source: nil},
		vClearAttributes:             &ConnVClearAttributesMethod{source: nil},
		zRandMemberWithScores:        &ConnZRandMemberWithScoresMethod{source: nil},
		bFReserveExpansion:           &ConnBFReserveExpansionMethod{source: nil},
		clientKill:                   &ConnClientKillMethod{source: nil},
		clusterForget:                &ConnClusterForgetMethod{source: nil},
		rPush:                        &ConnRPushMethod{source: nil},
		fTSynUpdate:                  &ConnFTSynUpdateMethod{source: nil},
		pubSubShardNumSub:            &ConnPubSubShardNumSubMethod{source: nil},
		rPopLPush:                    &ConnRPopLPushMethod{source: nil},
		zRangeByScore:                &ConnZRangeByScoreMethod{source: nil},
		vInfo:                        &ConnVInfoMethod{source: nil},
		xPendingExt:                  &ConnXPendingExtMethod{source: nil},
		wait:                         &ConnWaitMethod{source: nil},
		xGroupCreate:                 &ConnXGroupCreateMethod{source: nil},
		setBit:                       &ConnSetBitMethod{source: nil},
		xAdd:                         &ConnXAddMethod{source: nil},
		clusterMyShardID:             &ConnClusterMyShardIDMethod{source: nil},
		zInterStore:                  &ConnZInterStoreMethod{source: nil},
		xTrimMinIDMode:               &ConnXTrimMinIDModeMethod{source: nil},
		xRead:                        &ConnXReadMethod{source: nil},
		cMSInitByDim:                 &ConnCMSInitByDimMethod{source: nil},
		zRevRangeByScore:             &ConnZRevRangeByScoreMethod{source: nil},
		tSRevRangeWithArgs:           &ConnTSRevRangeWithArgsMethod{source: nil},
		vGetAttr:                     &ConnVGetAttrMethod{source: nil},
		zDiffWithScores:              &ConnZDiffWithScoresMethod{source: nil},
		clusterShards:                &ConnClusterShardsMethod{source: nil},
		scriptExists:                 &ConnScriptExistsMethod{source: nil},
		vLinks:                       &ConnVLinksMethod{source: nil},
		expireGT:                     &ConnExpireGTMethod{source: nil},
		clusterCountKeysInSlot:       &ConnClusterCountKeysInSlotMethod{source: nil},
		functionDelete:               &ConnFunctionDeleteMethod{source: nil},
		jSONObjLen:                   &ConnJSONObjLenMethod{source: nil},
		configRewrite:                &ConnConfigRewriteMethod{source: nil},
		randomKey:                    &ConnRandomKeyMethod{source: nil},
		expireXX:                     &ConnExpireXXMethod{source: nil},
		strLen:                       &ConnStrLenMethod{source: nil},
		zRemRangeByScore:             &ConnZRemRangeByScoreMethod{source: nil},
		clusterMeet:                  &ConnClusterMeetMethod{source: nil},
		clientGetName:                &ConnClientGetNameMethod{source: nil},
		vAdd:                         &ConnVAddMethod{source: nil},
		cFInfo:                       &ConnCFInfoMethod{source: nil},
		sortInterfaces:               &ConnSortInterfacesMethod{source: nil},
		lIndex:                       &ConnLIndexMethod{source: nil},
		clusterReplicate:             &ConnClusterReplicateMethod{source: nil},
		jSONArrLen:                   &ConnJSONArrLenMethod{source: nil},
		zAddNX:                       &ConnZAddNXMethod{source: nil},
		xRevRangeN:                   &ConnXRevRangeNMethod{source: nil},
		xClaim:                       &ConnXClaimMethod{source: nil},
		aCLList:                      &ConnACLListMethod{source: nil},
		exists:                       &ConnExistsMethod{source: nil},
		do:                           &ConnDoMethod{source: nil},
		tDigestMerge:                 &ConnTDigestMergeMethod{source: nil},
		keys:                         &ConnKeysMethod{source: nil},
		lInsertAfter:                 &ConnLInsertAfterMethod{source: nil},
		vSetAttr:                     &ConnVSetAttrMethod{source: nil},
		lastSave:                     &ConnLastSaveMethod{source: nil},
		lInsert:                      &ConnLInsertMethod{source: nil},
		jSONClear:                    &ConnJSONClearMethod{source: nil},
		tSAddWithArgs:                &ConnTSAddWithArgsMethod{source: nil},
		bLMPop:                       &ConnBLMPopMethod{source: nil},
		hSetEXWithArgs:               &ConnHSetEXWithArgsMethod{source: nil},
		evalSha:                      &ConnEvalShaMethod{source: nil},
		getEx:                        &ConnGetExMethod{source: nil},
		tSRange:                      &ConnTSRangeMethod{source: nil},
		getDel:                       &ConnGetDelMethod{source: nil},
		zPopMax:                      &ConnZPopMaxMethod{source: nil},
		pExpire:                      &ConnPExpireMethod{source: nil},
		echo:                         &ConnEchoMethod{source: nil},
		jSONObjKeys:                  &ConnJSONObjKeysMethod{source: nil},
		jSONNumIncrBy:                &ConnJSONNumIncrByMethod{source: nil},
		aCLLog:                       &ConnACLLogMethod{source: nil},
		zScore:                       &ConnZScoreMethod{source: nil},
		vSimWithArgsWithScores:       &ConnVSimWithArgsWithScoresMethod{source: nil},
		zRangeByLex:                  &ConnZRangeByLexMethod{source: nil},
		vRandMember:                  &ConnVRandMemberMethod{source: nil},
		hGet:                         &ConnHGetMethod{source: nil},
		hMGet:                        &ConnHMGetMethod{source: nil},
		hStrLen:                      &ConnHStrLenMethod{source: nil},
		hExpireAtWithArgs:            &ConnHExpireAtWithArgsMethod{source: nil},
		hIncrBy:                      &ConnHIncrByMethod{source: nil},
		fTCursorRead:                 &ConnFTCursorReadMethod{source: nil},
		jSONToggle:                   &ConnJSONToggleMethod{source: nil},
		bitPos:                       &ConnBitPosMethod{source: nil},
		tDigestAdd:                   &ConnTDigestAddMethod{source: nil},
		hExpireAt:                    &ConnHExpireAtMethod{source: nil},
		jSONStrLen:                   &ConnJSONStrLenMethod{source: nil},
		vSim:                         &ConnVSimMethod{source: nil},
		geoRadius:                    &ConnGeoRadiusMethod{source: nil},
		clientKillByFilter:           &ConnClientKillByFilterMethod{source: nil},
		sMembersMap:                  &ConnSMembersMapMethod{source: nil},
		jSONArrPop:                   &ConnJSONArrPopMethod{source: nil},
		fTAliasUpdate:                &ConnFTAliasUpdateMethod{source: nil},
		sPopN:                        &ConnSPopNMethod{source: nil},
		jSONArrAppend:                &ConnJSONArrAppendMethod{source: nil},
		objectEncoding:               &ConnObjectEncodingMethod{source: nil},
		hScanNoValues:                &ConnHScanNoValuesMethod{source: nil},
		zAddLT:                       &ConnZAddLTMethod{source: nil},
		zUnionWithScores:             &ConnZUnionWithScoresMethod{source: nil},
		rPop:                         &ConnRPopMethod{source: nil},
		bFReserveWithArgs:            &ConnBFReserveWithArgsMethod{source: nil},
		tDigestMax:                   &ConnTDigestMaxMethod{source: nil},
		bZMPop:                       &ConnBZMPopMethod{source: nil},
		ping:                         &ConnPingMethod{source: nil},
		slaveOf:                      &ConnSlaveOfMethod{source: nil},
		geoRadiusByMember:            &ConnGeoRadiusByMemberMethod{source: nil},
		bitOpAndOr:                   &ConnBitOpAndOrMethod{source: nil},
		sPop:                         &ConnSPopMethod{source: nil},
		vDim:                         &ConnVDimMethod{source: nil},
		_select:                      &ConnSelectMethod{source: nil},
		tDigestReset:                 &ConnTDigestResetMethod{source: nil},
		functionDump:                 &ConnFunctionDumpMethod{source: nil},
		hExists:                      &ConnHExistsMethod{source: nil},
		tSIncrBy:                     &ConnTSIncrByMethod{source: nil},
		getSet:                       &ConnGetSetMethod{source: nil},
		setNX:                        &ConnSetNXMethod{source: nil},
		tDigestRevRank:               &ConnTDigestRevRankMethod{source: nil},
		aCLCatArgs:                   &ConnACLCatArgsMethod{source: nil},
		tDigestCDF:                   &ConnTDigestCDFMethod{source: nil},
		jSONArrIndexWithArgs:         &ConnJSONArrIndexWithArgsMethod{source: nil},
		expireAt:                     &ConnExpireAtMethod{source: nil},
		sort:                         &ConnSortMethod{source: nil},
		zAddArgsIncr:                 &ConnZAddArgsIncrMethod{source: nil},
		configResetStat:              &ConnConfigResetStatMethod{source: nil},
		clusterFailover:              &ConnClusterFailoverMethod{source: nil},
		clientSetInfo:                &ConnClientSetInfoMethod{source: nil},
		tDigestQuantile:              &ConnTDigestQuantileMethod{source: nil},
		jSONMerge:                    &ConnJSONMergeMethod{source: nil},
		clientUnpause:                &ConnClientUnpauseMethod{source: nil},
		bFReserve:                    &ConnBFReserveMethod{source: nil},
		geoPos:                       &ConnGeoPosMethod{source: nil},
		clusterCountFailureReports:   &ConnClusterCountFailureReportsMethod{source: nil},
		zRangeWithScores:             &ConnZRangeWithScoresMethod{source: nil},
		vRem:                         &ConnVRemMethod{source: nil},
		incrBy:                       &ConnIncrByMethod{source: nil},
		clusterGetKeysInSlot:         &ConnClusterGetKeysInSlotMethod{source: nil},
		zUnion:                       &ConnZUnionMethod{source: nil},
		xGroupCreateConsumer:         &ConnXGroupCreateConsumerMethod{source: nil},
		cFExists:                     &ConnCFExistsMethod{source: nil},
		zCard:                        &ConnZCardMethod{source: nil},
		tSCreateRuleWithArgs:         &ConnTSCreateRuleWithArgsMethod{source: nil},
		tDigestByRevRank:             &ConnTDigestByRevRankMethod{source: nil},
		clientSetName:                &ConnClientSetNameMethod{source: nil},
		tSMRangeWithArgs:             &ConnTSMRangeWithArgsMethod{source: nil},
		topKReserveWithOptions:       &ConnTopKReserveWithOptionsMethod{source: nil},
		bitOpOr:                      &ConnBitOpOrMethod{source: nil},
		infoMap:                      &ConnInfoMapMethod{source: nil},
		sScan:                        &ConnSScanMethod{source: nil},
		functionLoad:                 &ConnFunctionLoadMethod{source: nil},
		hPExpireWithArgs:             &ConnHPExpireWithArgsMethod{source: nil},
		bFInfoCapacity:               &ConnBFInfoCapacityMethod{source: nil},
		persist:                      &ConnPersistMethod{source: nil},
		sIsMember:                    &ConnSIsMemberMethod{source: nil},
		xDel:                         &ConnXDelMethod{source: nil},
		tSCreateWithArgs:             &ConnTSCreateWithArgsMethod{source: nil},
		xInfoStream:                  &ConnXInfoStreamMethod{source: nil},
		scriptFlush:                  &ConnScriptFlushMethod{source: nil},
		fTSpellCheck:                 &ConnFTSpellCheckMethod{source: nil},
		zRevRangeByLex:               &ConnZRevRangeByLexMethod{source: nil},
		functionLoadReplace:          &ConnFunctionLoadReplaceMethod{source: nil},
		jSONArrTrim:                  &ConnJSONArrTrimMethod{source: nil},
		objectFreq:                   &ConnObjectFreqMethod{source: nil},
		jSONArrIndex:                 &ConnJSONArrIndexMethod{source: nil},
		tSCreate:                     &ConnTSCreateMethod{source: nil},
		bFInfoSize:                   &ConnBFInfoSizeMethod{source: nil},
		jSONSet:                      &ConnJSONSetMethod{source: nil},
		bLMove:                       &ConnBLMoveMethod{source: nil},
		zRangeArgs:                   &ConnZRangeArgsMethod{source: nil},
		lPush:                        &ConnLPushMethod{source: nil},
		zRandMember:                  &ConnZRandMemberMethod{source: nil},
		clusterDelSlots:              &ConnClusterDelSlotsMethod{source: nil},
		command:                      &ConnCommandMethod{source: nil},
		expireNX:                     &ConnExpireNXMethod{source: nil},
		sDiff:                        &ConnSDiffMethod{source: nil},
		fCallRo:                      &ConnFCallRoMethod{source: nil},
		hKeys:                        &ConnHKeysMethod{source: nil},
		flushDB:                      &ConnFlushDBMethod{source: nil},
		zDiff:                        &ConnZDiffMethod{source: nil},
		flushDBAsync:                 &ConnFlushDBAsyncMethod{source: nil},
		tSMRevRangeWithArgs:          &ConnTSMRevRangeWithArgsMethod{source: nil},
		clusterKeySlot:               &ConnClusterKeySlotMethod{source: nil},
		rPushX:                       &ConnRPushXMethod{source: nil},
		cFReserveBucketSize:          &ConnCFReserveBucketSizeMethod{source: nil},
		tDigestTrimmedMean:           &ConnTDigestTrimmedMeanMethod{source: nil},
		fTAliasAdd:                   &ConnFTAliasAddMethod{source: nil},
		cMSMergeWithWeight:           &ConnCMSMergeWithWeightMethod{source: nil},
		clusterDelSlotsRange:         &ConnClusterDelSlotsRangeMethod{source: nil},
		clientPause:                  &ConnClientPauseMethod{source: nil},
		vSimWithScores:               &ConnVSimWithScoresMethod{source: nil},
		lPosCount:                    &ConnLPosCountMethod{source: nil},
		hRandFieldWithValues:         &ConnHRandFieldWithValuesMethod{source: nil},
		xReadStreams:                 &ConnXReadStreamsMethod{source: nil},
		hIncrByFloat:                 &ConnHIncrByFloatMethod{source: nil},
		topKAdd:                      &ConnTopKAddMethod{source: nil},
		tSInfo:                       &ConnTSInfoMethod{source: nil},
		mGet:                         &ConnMGetMethod{source: nil},
		bitOpDiff1:                   &ConnBitOpDiff1Method{source: nil},
		scanType:                     &ConnScanTypeMethod{source: nil},
		jSONArrInsert:                &ConnJSONArrInsertMethod{source: nil},
		txPipelined:                  &ConnTxPipelinedMethod{source: nil},
		cFScanDump:                   &ConnCFScanDumpMethod{source: nil},
		hSetEX:                       &ConnHSetEXMethod{source: nil},
		bFInfoArg:                    &ConnBFInfoArgMethod{source: nil},
		sDiffStore:                   &ConnSDiffStoreMethod{source: nil},
		xAck:                         &ConnXAckMethod{source: nil},
		hExpireWithArgs:              &ConnHExpireWithArgsMethod{source: nil},
		bFMAdd:                       &ConnBFMAddMethod{source: nil},
		functionFlushAsync:           &ConnFunctionFlushAsyncMethod{source: nil},
		auth:                         &ConnAuthMethod{source: nil},
		txPipeline:                   &ConnTxPipelineMethod{source: nil},
		functionRestore:              &ConnFunctionRestoreMethod{source: nil},
		clientID:                     &ConnClientIDMethod{source: nil},
		jSONType:                     &ConnJSONTypeMethod{source: nil},
		configSet:                    &ConnConfigSetMethod{source: nil},
		zInterCard:                   &ConnZInterCardMethod{source: nil},
		zRangeByScoreWithScores:      &ConnZRangeByScoreWithScoresMethod{source: nil},
		zRankWithScore:               &ConnZRankWithScoreMethod{source: nil},
		lInsertBefore:                &ConnLInsertBeforeMethod{source: nil},
		xTrimMinIDApproxMode:         &ConnXTrimMinIDApproxModeMethod{source: nil},
		sInter:                       &ConnSInterMethod{source: nil},
		xGroupDestroy:                &ConnXGroupDestroyMethod{source: nil},
		aCLLogReset:                  &ConnACLLogResetMethod{source: nil},
		bitFieldRO:                   &ConnBitFieldROMethod{source: nil},
		geoHash:                      &ConnGeoHashMethod{source: nil},
		bZPopMax:                     &ConnBZPopMaxMethod{source: nil},
		aCLDryRun:                    &ConnACLDryRunMethod{source: nil},
		migrate:                      &ConnMigrateMethod{source: nil},
		memoryUsage:                  &ConnMemoryUsageMethod{source: nil},
		fTExplain:                    &ConnFTExplainMethod{source: nil},
		cFDel:                        &ConnCFDelMethod{source: nil},
		hPExpire:                     &ConnHPExpireMethod{source: nil},
		zMPop:                        &ConnZMPopMethod{source: nil},
		zRangeStore:                  &ConnZRangeStoreMethod{source: nil},
		cFReserveExpansion:           &ConnCFReserveExpansionMethod{source: nil},
		hPExpireTime:                 &ConnHPExpireTimeMethod{source: nil},
		cFCount:                      &ConnCFCountMethod{source: nil},
		zCount:                       &ConnZCountMethod{source: nil},
		tDigestCreate:                &ConnTDigestCreateMethod{source: nil},
		geoSearchLocation:            &ConnGeoSearchLocationMethod{source: nil},
		xAckDel:                      &ConnXAckDelMethod{source: nil},
		sInterStore:                  &ConnSInterStoreMethod{source: nil},
		geoRadiusByMemberStore:       &ConnGeoRadiusByMemberStoreMethod{source: nil},
		zDiffStore:                   &ConnZDiffStoreMethod{source: nil},
		del:                          &ConnDelMethod{source: nil},
		functionList:                 &ConnFunctionListMethod{source: nil},
		tSDeleteRule:                 &ConnTSDeleteRuleMethod{source: nil},
		tSDecrBy:                     &ConnTSDecrByMethod{source: nil},
		decrBy:                       &ConnDecrByMethod{source: nil},
		fT_List:                      &ConnFT_ListMethod{source: nil},
		tSDel:                        &ConnTSDelMethod{source: nil},
		hRandField:                   &ConnHRandFieldMethod{source: nil},
		vCard:                        &ConnVCardMethod{source: nil},
		tSInfoWithArgs:               &ConnTSInfoWithArgsMethod{source: nil},
		zUnionStore:                  &ConnZUnionStoreMethod{source: nil},
		sPublish:                     &ConnSPublishMethod{source: nil},
		sCard:                        &ConnSCardMethod{source: nil},
		xGroupCreateMkStream:         &ConnXGroupCreateMkStreamMethod{source: nil},
		fTSearch:                     &ConnFTSearchMethod{source: nil},
		hGetEXWithArgs:               &ConnHGetEXWithArgsMethod{source: nil},
		bitOpDiff:                    &ConnBitOpDiffMethod{source: nil},
		hScan:                        &ConnHScanMethod{source: nil},
		cFAddNX:                      &ConnCFAddNXMethod{source: nil},
		xInfoConsumers:               &ConnXInfoConsumersMethod{source: nil},
		pubSubNumSub:                 &ConnPubSubNumSubMethod{source: nil},
		close:                        &ConnCloseMethod{source: nil},
		jSONStrAppend:                &ConnJSONStrAppendMethod{source: nil},
		eval:                         &ConnEvalMethod{source: nil},
		bFScanDump:                   &ConnBFScanDumpMethod{source: nil},
		zInterWithScores:             &ConnZInterWithScoresMethod{source: nil},
		xAutoClaimJustID:             &ConnXAutoClaimJustIDMethod{source: nil},
		commandGetKeys:               &ConnCommandGetKeysMethod{source: nil},
		xTrimMaxLen:                  &ConnXTrimMaxLenMethod{source: nil},
		xRangeN:                      &ConnXRangeNMethod{source: nil},
		pFCount:                      &ConnPFCountMethod{source: nil},
		lRange:                       &ConnLRangeMethod{source: nil},
		xGroupSetID:                  &ConnXGroupSetIDMethod{source: nil},
		pubSubChannels:               &ConnPubSubChannelsMethod{source: nil},
		getRange:                     &ConnGetRangeMethod{source: nil},
		clientInfo:                   &ConnClientInfoMethod{source: nil},
		pipeline:                     &ConnPipelineMethod{source: nil},
		xClaimJustID:                 &ConnXClaimJustIDMethod{source: nil},
		restoreReplace:               &ConnRestoreReplaceMethod{source: nil},
		hVals:                        &ConnHValsMethod{source: nil},
		shutdownNoSave:               &ConnShutdownNoSaveMethod{source: nil},
		expireTime:                   &ConnExpireTimeMethod{source: nil},
		aCLCat:                       &ConnACLCatMethod{source: nil},
		cFReserveMaxIterations:       &ConnCFReserveMaxIterationsMethod{source: nil},
		xGroupDelConsumer:            &ConnXGroupDelConsumerMethod{source: nil},
		fTSynUpdateWithArgs:          &ConnFTSynUpdateWithArgsMethod{source: nil},
		set:                          &ConnSetMethod{source: nil},
		sync:                         &ConnSyncMethod{source: nil},
		flushAllAsync:                &ConnFlushAllAsyncMethod{source: nil},
		info:                         &ConnInfoMethod{source: nil},
		authACL:                      &ConnAuthACLMethod{source: nil},
		pubSubShardChannels:          &ConnPubSubShardChannelsMethod{source: nil},
		tSAdd:                        &ConnTSAddMethod{source: nil},
		tSDecrByWithArgs:             &ConnTSDecrByWithArgsMethod{source: nil},
		cFInsert:                     &ConnCFInsertMethod{source: nil},
		cFReserveWithArgs:            &ConnCFReserveWithArgsMethod{source: nil},
		sMove:                        &ConnSMoveMethod{source: nil},
		topKList:                     &ConnTopKListMethod{source: nil},
		zScan:                        &ConnZScanMethod{source: nil},
		clientList:                   &ConnClientListMethod{source: nil},
		expire:                       &ConnExpireMethod{source: nil},
		bFAdd:                        &ConnBFAddMethod{source: nil},
		hGetEX:                       &ConnHGetEXMethod{source: nil},
		monitor:                      &ConnMonitorMethod{source: nil},
		hello:                        &ConnHelloMethod{source: nil},
		sUnion:                       &ConnSUnionMethod{source: nil},
		time:                         &ConnTimeMethod{source: nil},
		bRPop:                        &ConnBRPopMethod{source: nil},
		bitOpAnd:                     &ConnBitOpAndMethod{source: nil},
		clusterMyID:                  &ConnClusterMyIDMethod{source: nil},
		fCall:                        &ConnFCallMethod{source: nil},
		tSMAdd:                       &ConnTSMAddMethod{source: nil},
		zAdd:                         &ConnZAddMethod{source: nil},
		bgRewriteAOF:                 &ConnBgRewriteAOFMethod{source: nil},
		touch:                        &ConnTouchMethod{source: nil},
		xPending:                     &ConnXPendingMethod{source: nil},
		clusterResetSoft:             &ConnClusterResetSoftMethod{source: nil},
		bFMExists:                    &ConnBFMExistsMethod{source: nil},
		bFInfo:                       &ConnBFInfoMethod{source: nil},
		objectIdleTime:               &ConnObjectIdleTimeMethod{source: nil},
		fTAliasDel:                   &ConnFTAliasDelMethod{source: nil},
		tDigestInfo:                  &ConnTDigestInfoMethod{source: nil},
		renameNX:                     &ConnRenameNXMethod{source: nil},
		cMSMerge:                     &ConnCMSMergeMethod{source: nil},
		xLen:                         &ConnXLenMethod{source: nil},
		topKInfo:                     &ConnTopKInfoMethod{source: nil},
		fTInfo:                       &ConnFTInfoMethod{source: nil},
		bZPopMin:                     &ConnBZPopMinMethod{source: nil},
		slowLogGet:                   &ConnSlowLogGetMethod{source: nil},
		restore:                      &ConnRestoreMethod{source: nil},
		bLPop:                        &ConnBLPopMethod{source: nil},
		jSONMSetArgs:                 &ConnJSONMSetArgsMethod{source: nil},
		decr:                         &ConnDecrMethod{source: nil},
		sRem:                         &ConnSRemMethod{source: nil},
		tSMGet:                       &ConnTSMGetMethod{source: nil},
		xInfoStreamFull:              &ConnXInfoStreamFullMethod{source: nil},
		hGetAll:                      &ConnHGetAllMethod{source: nil},
		tSCreateRule:                 &ConnTSCreateRuleMethod{source: nil},
		jSONGet:                      &ConnJSONGetMethod{source: nil},
		append:                       &ConnAppendMethod{source: nil},
		clusterAddSlotsRange:         &ConnClusterAddSlotsRangeMethod{source: nil},
		fTSpellCheckWithArgs:         &ConnFTSpellCheckWithArgsMethod{source: nil},
		jSONGetWithArgs:              &ConnJSONGetWithArgsMethod{source: nil},
		pExpireAt:                    &ConnPExpireAtMethod{source: nil},
		clientUnblockWithError:       &ConnClientUnblockWithErrorMethod{source: nil},
		lCS:                          &ConnLCSMethod{source: nil},
		bgSave:                       &ConnBgSaveMethod{source: nil},
		topKQuery:                    &ConnTopKQueryMethod{source: nil},
		sortStore:                    &ConnSortStoreMethod{source: nil},
		pubSubNumPat:                 &ConnPubSubNumPatMethod{source: nil},
		bRPopLPush:                   &ConnBRPopLPushMethod{source: nil},
		zPopMin:                      &ConnZPopMinMethod{source: nil},
	}
}

func NewConnClassFrom(source *v9src.Conn) data.ClassStmt {
	return &ConnClass{
		source:                       source,
		cMSQuery:                     &ConnCMSQueryMethod{source: source},
		bFInsert:                     &ConnBFInsertMethod{source: source},
		copy:                         &ConnCopyMethod{source: source},
		zRandMember:                  &ConnZRandMemberMethod{source: source},
		vSim:                         &ConnVSimMethod{source: source},
		clientPause:                  &ConnClientPauseMethod{source: source},
		vGetAttr:                     &ConnVGetAttrMethod{source: source},
		hGet:                         &ConnHGetMethod{source: source},
		hGetAll:                      &ConnHGetAllMethod{source: source},
		zUnionWithScores:             &ConnZUnionWithScoresMethod{source: source},
		jSONArrIndex:                 &ConnJSONArrIndexMethod{source: source},
		sUnionStore:                  &ConnSUnionStoreMethod{source: source},
		bFReserveExpansion:           &ConnBFReserveExpansionMethod{source: source},
		lCS:                          &ConnLCSMethod{source: source},
		bitCount:                     &ConnBitCountMethod{source: source},
		hPExpireTime:                 &ConnHPExpireTimeMethod{source: source},
		sMove:                        &ConnSMoveMethod{source: source},
		vEmb:                         &ConnVEmbMethod{source: source},
		bZPopMin:                     &ConnBZPopMinMethod{source: source},
		bZMPop:                       &ConnBZMPopMethod{source: source},
		clusterAddSlots:              &ConnClusterAddSlotsMethod{source: source},
		topKInfo:                     &ConnTopKInfoMethod{source: source},
		txPipeline:                   &ConnTxPipelineMethod{source: source},
		zUnion:                       &ConnZUnionMethod{source: source},
		bLMPop:                       &ConnBLMPopMethod{source: source},
		zAddArgs:                     &ConnZAddArgsMethod{source: source},
		clusterReplicate:             &ConnClusterReplicateMethod{source: source},
		tDigestCreateWithCompression: &ConnTDigestCreateWithCompressionMethod{source: source},
		topKCount:                    &ConnTopKCountMethod{source: source},
		lSet:                         &ConnLSetMethod{source: source},
		bitPos:                       &ConnBitPosMethod{source: source},
		swapDB:                       &ConnSwapDBMethod{source: source},
		jSONGet:                      &ConnJSONGetMethod{source: source},
		cFReserveMaxIterations:       &ConnCFReserveMaxIterationsMethod{source: source},
		hSetEX:                       &ConnHSetEXMethod{source: source},
		sRandMember:                  &ConnSRandMemberMethod{source: source},
		cFAdd:                        &ConnCFAddMethod{source: source},
		objectEncoding:               &ConnObjectEncodingMethod{source: source},
		keys:                         &ConnKeysMethod{source: source},
		tSInfo:                       &ConnTSInfoMethod{source: source},
		objectFreq:                   &ConnObjectFreqMethod{source: source},
		geoRadiusByMember:            &ConnGeoRadiusByMemberMethod{source: source},
		tSAdd:                        &ConnTSAddMethod{source: source},
		fTCursorDel:                  &ConnFTCursorDelMethod{source: source},
		sInterStore:                  &ConnSInterStoreMethod{source: source},
		hPExpire:                     &ConnHPExpireMethod{source: source},
		commandGetKeys:               &ConnCommandGetKeysMethod{source: source},
		fCall:                        &ConnFCallMethod{source: source},
		jSONArrTrim:                  &ConnJSONArrTrimMethod{source: source},
		tSQueryIndex:                 &ConnTSQueryIndexMethod{source: source},
		xPending:                     &ConnXPendingMethod{source: source},
		debugObject:                  &ConnDebugObjectMethod{source: source},
		zRevRange:                    &ConnZRevRangeMethod{source: source},
		bitOpAndOr:                   &ConnBitOpAndOrMethod{source: source},
		xRead:                        &ConnXReadMethod{source: source},
		jSONMSet:                     &ConnJSONMSetMethod{source: source},
		xGroupSetID:                  &ConnXGroupSetIDMethod{source: source},
		xAutoClaimJustID:             &ConnXAutoClaimJustIDMethod{source: source},
		evalSha:                      &ConnEvalShaMethod{source: source},
		tSRevRange:                   &ConnTSRevRangeMethod{source: source},
		flushAllAsync:                &ConnFlushAllAsyncMethod{source: source},
		bFScanDump:                   &ConnBFScanDumpMethod{source: source},
		zCard:                        &ConnZCardMethod{source: source},
		migrate:                      &ConnMigrateMethod{source: source},
		rPop:                         &ConnRPopMethod{source: source},
		expireLT:                     &ConnExpireLTMethod{source: source},
		hExpireAtWithArgs:            &ConnHExpireAtWithArgsMethod{source: source},
		pipelined:                    &ConnPipelinedMethod{source: source},
		bFInfoCapacity:               &ConnBFInfoCapacityMethod{source: source},
		fTAliasDel:                   &ConnFTAliasDelMethod{source: source},
		_select:                      &ConnSelectMethod{source: source},
		bFInfoFilters:                &ConnBFInfoFiltersMethod{source: source},
		tSDecrBy:                     &ConnTSDecrByMethod{source: source},
		vSimWithArgsWithScores:       &ConnVSimWithArgsWithScoresMethod{source: source},
		topKAdd:                      &ConnTopKAddMethod{source: source},
		hIncrBy:                      &ConnHIncrByMethod{source: source},
		hScanNoValues:                &ConnHScanNoValuesMethod{source: source},
		xTrimMinIDApprox:             &ConnXTrimMinIDApproxMethod{source: source},
		bFInfo:                       &ConnBFInfoMethod{source: source},
		xTrimMaxLenApproxMode:        &ConnXTrimMaxLenApproxModeMethod{source: source},
		sortInterfaces:               &ConnSortInterfacesMethod{source: source},
		lInsertBefore:                &ConnLInsertBeforeMethod{source: source},
		lPop:                         &ConnLPopMethod{source: source},
		scanType:                     &ConnScanTypeMethod{source: source},
		xRangeN:                      &ConnXRangeNMethod{source: source},
		clientKill:                   &ConnClientKillMethod{source: source},
		configSet:                    &ConnConfigSetMethod{source: source},
		bLMove:                       &ConnBLMoveMethod{source: source},
		save:                         &ConnSaveMethod{source: source},
		tSAddWithArgs:                &ConnTSAddWithArgsMethod{source: source},
		jSONType:                     &ConnJSONTypeMethod{source: source},
		setNX:                        &ConnSetNXMethod{source: source},
		xDelEx:                       &ConnXDelExMethod{source: source},
		fTSynDump:                    &ConnFTSynDumpMethod{source: source},
		hStrLen:                      &ConnHStrLenMethod{source: source},
		cFLoadChunk:                  &ConnCFLoadChunkMethod{source: source},
		vInfo:                        &ConnVInfoMethod{source: source},
		rPopLPush:                    &ConnRPopLPushMethod{source: source},
		incr:                         &ConnIncrMethod{source: source},
		zAdd:                         &ConnZAddMethod{source: source},
		xTrimMinID:                   &ConnXTrimMinIDMethod{source: source},
		hPersist:                     &ConnHPersistMethod{source: source},
		getEx:                        &ConnGetExMethod{source: source},
		hTTL:                         &ConnHTTLMethod{source: source},
		functionLoad:                 &ConnFunctionLoadMethod{source: source},
		ping:                         &ConnPingMethod{source: source},
		clusterCountKeysInSlot:       &ConnClusterCountKeysInSlotMethod{source: source},
		decr:                         &ConnDecrMethod{source: source},
		moduleLoadex:                 &ConnModuleLoadexMethod{source: source},
		clusterDelSlots:              &ConnClusterDelSlotsMethod{source: source},
		tSMRange:                     &ConnTSMRangeMethod{source: source},
		zAddXX:                       &ConnZAddXXMethod{source: source},
		clusterNodes:                 &ConnClusterNodesMethod{source: source},
		sPop:                         &ConnSPopMethod{source: source},
		zInterStore:                  &ConnZInterStoreMethod{source: source},
		tSIncrByWithArgs:             &ConnTSIncrByWithArgsMethod{source: source},
		vAddWithArgs:                 &ConnVAddWithArgsMethod{source: source},
		hGetDel:                      &ConnHGetDelMethod{source: source},
		zPopMax:                      &ConnZPopMaxMethod{source: source},
		xTrimMaxLenMode:              &ConnXTrimMaxLenModeMethod{source: source},
		vCard:                        &ConnVCardMethod{source: source},
		cMSInfo:                      &ConnCMSInfoMethod{source: source},
		jSONObjKeys:                  &ConnJSONObjKeysMethod{source: source},
		bFReserveNonScaling:          &ConnBFReserveNonScalingMethod{source: source},
		command:                      &ConnCommandMethod{source: source},
		hPTTL:                        &ConnHPTTLMethod{source: source},
		hExpire:                      &ConnHExpireMethod{source: source},
		zMScore:                      &ConnZMScoreMethod{source: source},
		jSONObjLen:                   &ConnJSONObjLenMethod{source: source},
		tSCreateRuleWithArgs:         &ConnTSCreateRuleWithArgsMethod{source: source},
		hGetEX:                       &ConnHGetEXMethod{source: source},
		jSONMSetArgs:                 &ConnJSONMSetArgsMethod{source: source},
		zUnionStore:                  &ConnZUnionStoreMethod{source: source},
		lPosCount:                    &ConnLPosCountMethod{source: source},
		_type:                        &ConnTypeMethod{source: source},
		bFExists:                     &ConnBFExistsMethod{source: source},
		clusterMeet:                  &ConnClusterMeetMethod{source: source},
		info:                         &ConnInfoMethod{source: source},
		setArgs:                      &ConnSetArgsMethod{source: source},
		bitOpDiff:                    &ConnBitOpDiffMethod{source: source},
		unlink:                       &ConnUnlinkMethod{source: source},
		hExpireAt:                    &ConnHExpireAtMethod{source: source},
		renameNX:                     &ConnRenameNXMethod{source: source},
		lLen:                         &ConnLLenMethod{source: source},
		clientKillByFilter:           &ConnClientKillByFilterMethod{source: source},
		clusterLinks:                 &ConnClusterLinksMethod{source: source},
		zInterCard:                   &ConnZInterCardMethod{source: source},
		clientList:                   &ConnClientListMethod{source: source},
		pExpireTime:                  &ConnPExpireTimeMethod{source: source},
		pubSubNumSub:                 &ConnPubSubNumSubMethod{source: source},
		setEx:                        &ConnSetExMethod{source: source},
		xAutoClaim:                   &ConnXAutoClaimMethod{source: source},
		bFMAdd:                       &ConnBFMAddMethod{source: source},
		jSONArrInsert:                &ConnJSONArrInsertMethod{source: source},
		expireAt:                     &ConnExpireAtMethod{source: source},
		clusterResetHard:             &ConnClusterResetHardMethod{source: source},
		zAddArgsIncr:                 &ConnZAddArgsIncrMethod{source: source},
		jSONArrPop:                   &ConnJSONArrPopMethod{source: source},
		echo:                         &ConnEchoMethod{source: source},
		evalRO:                       &ConnEvalROMethod{source: source},
		tDigestQuantile:              &ConnTDigestQuantileMethod{source: source},
		rPushX:                       &ConnRPushXMethod{source: source},
		zInter:                       &ConnZInterMethod{source: source},
		fTAlter:                      &ConnFTAlterMethod{source: source},
		jSONSet:                      &ConnJSONSetMethod{source: source},
		bgSave:                       &ConnBgSaveMethod{source: source},
		zCount:                       &ConnZCountMethod{source: source},
		randomKey:                    &ConnRandomKeyMethod{source: source},
		bFLoadChunk:                  &ConnBFLoadChunkMethod{source: source},
		string:                       &ConnStringMethod{source: source},
		xRevRange:                    &ConnXRevRangeMethod{source: source},
		expireNX:                     &ConnExpireNXMethod{source: source},
		cMSMerge:                     &ConnCMSMergeMethod{source: source},
		fTCreate:                     &ConnFTCreateMethod{source: source},
		lPopCount:                    &ConnLPopCountMethod{source: source},
		bFInfoItems:                  &ConnBFInfoItemsMethod{source: source},
		jSONArrLen:                   &ConnJSONArrLenMethod{source: source},
		sRandMemberN:                 &ConnSRandMemberNMethod{source: source},
		sMembersMap:                  &ConnSMembersMapMethod{source: source},
		getBit:                       &ConnGetBitMethod{source: source},
		clusterMyID:                  &ConnClusterMyIDMethod{source: source},
		clusterSlaves:                &ConnClusterSlavesMethod{source: source},
		lTrim:                        &ConnLTrimMethod{source: source},
		cFExists:                     &ConnCFExistsMethod{source: source},
		readOnly:                     &ConnReadOnlyMethod{source: source},
		zLexCount:                    &ConnZLexCountMethod{source: source},
		fTAggregate:                  &ConnFTAggregateMethod{source: source},
		hGetEXWithArgs:               &ConnHGetEXWithArgsMethod{source: source},
		xReadGroup:                   &ConnXReadGroupMethod{source: source},
		expireTime:                   &ConnExpireTimeMethod{source: source},
		bitPosSpan:                   &ConnBitPosSpanMethod{source: source},
		time:                         &ConnTimeMethod{source: source},
		zRevRangeWithScores:          &ConnZRevRangeWithScoresMethod{source: source},
		tSMAdd:                       &ConnTSMAddMethod{source: source},
		zIncrBy:                      &ConnZIncrByMethod{source: source},
		fTTagVals:                    &ConnFTTagValsMethod{source: source},
		fTSpellCheckWithArgs:         &ConnFTSpellCheckWithArgsMethod{source: source},
		functionDelete:               &ConnFunctionDeleteMethod{source: source},
		xPendingExt:                  &ConnXPendingExtMethod{source: source},
		geoDist:                      &ConnGeoDistMethod{source: source},
		sMembers:                     &ConnSMembersMethod{source: source},
		xGroupDelConsumer:            &ConnXGroupDelConsumerMethod{source: source},
		getSet:                       &ConnGetSetMethod{source: source},
		jSONArrTrimWithArgs:          &ConnJSONArrTrimWithArgsMethod{source: source},
		clusterKeySlot:               &ConnClusterKeySlotMethod{source: source},
		lPush:                        &ConnLPushMethod{source: source},
		aCLLog:                       &ConnACLLogMethod{source: source},
		jSONDebugMemory:              &ConnJSONDebugMemoryMethod{source: source},
		tDigestMin:                   &ConnTDigestMinMethod{source: source},
		bZPopMax:                     &ConnBZPopMaxMethod{source: source},
		aCLCat:                       &ConnACLCatMethod{source: source},
		fTSearchWithArgs:             &ConnFTSearchWithArgsMethod{source: source},
		fTDropIndexWithArgs:          &ConnFTDropIndexWithArgsMethod{source: source},
		configRewrite:                &ConnConfigRewriteMethod{source: source},
		tDigestInfo:                  &ConnTDigestInfoMethod{source: source},
		bitOpAnd:                     &ConnBitOpAndMethod{source: source},
		evalShaRO:                    &ConnEvalShaROMethod{source: source},
		persist:                      &ConnPersistMethod{source: source},
		cMSInitByDim:                 &ConnCMSInitByDimMethod{source: source},
		readWrite:                    &ConnReadWriteMethod{source: source},
		fTSynUpdateWithArgs:          &ConnFTSynUpdateWithArgsMethod{source: source},
		cFMExists:                    &ConnCFMExistsMethod{source: source},
		functionDump:                 &ConnFunctionDumpMethod{source: source},
		fTExplainWithArgs:            &ConnFTExplainWithArgsMethod{source: source},
		clusterCountFailureReports:   &ConnClusterCountFailureReportsMethod{source: source},
		monitor:                      &ConnMonitorMethod{source: source},
		geoSearchLocation:            &ConnGeoSearchLocationMethod{source: source},
		bFInfoArg:                    &ConnBFInfoArgMethod{source: source},
		objectIdleTime:               &ConnObjectIdleTimeMethod{source: source},
		quit:                         &ConnQuitMethod{source: source},
		jSONNumIncrBy:                &ConnJSONNumIncrByMethod{source: source},
		setBit:                       &ConnSetBitMethod{source: source},
		jSONStrAppend:                &ConnJSONStrAppendMethod{source: source},
		clusterResetSoft:             &ConnClusterResetSoftMethod{source: source},
		lIndex:                       &ConnLIndexMethod{source: source},
		bFReserveWithArgs:            &ConnBFReserveWithArgsMethod{source: source},
		waitAOF:                      &ConnWaitAOFMethod{source: source},
		bLPop:                        &ConnBLPopMethod{source: source},
		xGroupCreateMkStream:         &ConnXGroupCreateMkStreamMethod{source: source},
		cFInsertNX:                   &ConnCFInsertNXMethod{source: source},
		mGet:                         &ConnMGetMethod{source: source},
		bitOpOr:                      &ConnBitOpOrMethod{source: source},
		xRevRangeN:                   &ConnXRevRangeNMethod{source: source},
		vRandMember:                  &ConnVRandMemberMethod{source: source},
		aCLCatArgs:                   &ConnACLCatArgsMethod{source: source},
		geoSearch:                    &ConnGeoSearchMethod{source: source},
		cFInfo:                       &ConnCFInfoMethod{source: source},
		hIncrByFloat:                 &ConnHIncrByFloatMethod{source: source},
		infoMap:                      &ConnInfoMapMethod{source: source},
		hMGet:                        &ConnHMGetMethod{source: source},
		topKQuery:                    &ConnTopKQueryMethod{source: source},
		slaveOf:                      &ConnSlaveOfMethod{source: source},
		tSDeleteRule:                 &ConnTSDeleteRuleMethod{source: source},
		addHook:                      &ConnAddHookMethod{source: source},
		jSONStrLen:                   &ConnJSONStrLenMethod{source: source},
		clientInfo:                   &ConnClientInfoMethod{source: source},
		fTExplain:                    &ConnFTExplainMethod{source: source},
		cFInsert:                     &ConnCFInsertMethod{source: source},
		sScan:                        &ConnSScanMethod{source: source},
		expireGT:                     &ConnExpireGTMethod{source: source},
		fTDictDel:                    &ConnFTDictDelMethod{source: source},
		tSCreate:                     &ConnTSCreateMethod{source: source},
		clientGetName:                &ConnClientGetNameMethod{source: source},
		tDigestByRevRank:             &ConnTDigestByRevRankMethod{source: source},
		pFAdd:                        &ConnPFAddMethod{source: source},
		topKList:                     &ConnTopKListMethod{source: source},
		sIsMember:                    &ConnSIsMemberMethod{source: source},
		clientSetInfo:                &ConnClientSetInfoMethod{source: source},
		functionKill:                 &ConnFunctionKillMethod{source: source},
		shutdownNoSave:               &ConnShutdownNoSaveMethod{source: source},
		zDiffWithScores:              &ConnZDiffWithScoresMethod{source: source},
		zRevRangeByLex:               &ConnZRevRangeByLexMethod{source: source},
		tDigestAdd:                   &ConnTDigestAddMethod{source: source},
		bitField:                     &ConnBitFieldMethod{source: source},
		fTDropIndex:                  &ConnFTDropIndexMethod{source: source},
		zRangeArgs:                   &ConnZRangeArgsMethod{source: source},
		zRankWithScore:               &ConnZRankWithScoreMethod{source: source},
		clusterSlots:                 &ConnClusterSlotsMethod{source: source},
		geoAdd:                       &ConnGeoAddMethod{source: source},
		xRange:                       &ConnXRangeMethod{source: source},
		vRandMemberCount:             &ConnVRandMemberCountMethod{source: source},
		bitOpOne:                     &ConnBitOpOneMethod{source: source},
		shutdown:                     &ConnShutdownMethod{source: source},
		tDigestRank:                  &ConnTDigestRankMethod{source: source},
		sInterCard:                   &ConnSInterCardMethod{source: source},
		zDiffStore:                   &ConnZDiffStoreMethod{source: source},
		sortRO:                       &ConnSortROMethod{source: source},
		restore:                      &ConnRestoreMethod{source: source},
		zPopMin:                      &ConnZPopMinMethod{source: source},
		topKListWithCount:            &ConnTopKListWithCountMethod{source: source},
		tSMRangeWithArgs:             &ConnTSMRangeWithArgsMethod{source: source},
		topKReserve:                  &ConnTopKReserveMethod{source: source},
		bFReserve:                    &ConnBFReserveMethod{source: source},
		sort:                         &ConnSortMethod{source: source},
		pTTL:                         &ConnPTTLMethod{source: source},
		sInter:                       &ConnSInterMethod{source: source},
		sPopN:                        &ConnSPopNMethod{source: source},
		flushDBAsync:                 &ConnFlushDBAsyncMethod{source: source},
		clientUnblock:                &ConnClientUnblockMethod{source: source},
		lMPop:                        &ConnLMPopMethod{source: source},
		getRange:                     &ConnGetRangeMethod{source: source},
		flushDB:                      &ConnFlushDBMethod{source: source},
		expireXX:                     &ConnExpireXXMethod{source: source},
		scan:                         &ConnScanMethod{source: source},
		functionLoadReplace:          &ConnFunctionLoadReplaceMethod{source: source},
		zScan:                        &ConnZScanMethod{source: source},
		hSetEXWithArgs:               &ConnHSetEXWithArgsMethod{source: source},
		clusterFailover:              &ConnClusterFailoverMethod{source: source},
		zRandMemberWithScores:        &ConnZRandMemberWithScoresMethod{source: source},
		hExpireTime:                  &ConnHExpireTimeMethod{source: source},
		hExpireWithArgs:              &ConnHExpireWithArgsMethod{source: source},
		bitOpXor:                     &ConnBitOpXorMethod{source: source},
		sDiff:                        &ConnSDiffMethod{source: source},
		pipeline:                     &ConnPipelineMethod{source: source},
		zRangeByScoreWithScores:      &ConnZRangeByScoreWithScoresMethod{source: source},
		cMSIncrBy:                    &ConnCMSIncrByMethod{source: source},
		tSAlter:                      &ConnTSAlterMethod{source: source},
		authACL:                      &ConnAuthACLMethod{source: source},
		xTrimMaxLenApprox:            &ConnXTrimMaxLenApproxMethod{source: source},
		hScan:                        &ConnHScanMethod{source: source},
		jSONToggle:                   &ConnJSONToggleMethod{source: source},
		clusterShards:                &ConnClusterShardsMethod{source: source},
		tSRangeWithArgs:              &ConnTSRangeWithArgsMethod{source: source},
		hRandField:                   &ConnHRandFieldMethod{source: source},
		dBSize:                       &ConnDBSizeMethod{source: source},
		bitFieldRO:                   &ConnBitFieldROMethod{source: source},
		lInsert:                      &ConnLInsertMethod{source: source},
		tDigestTrimmedMean:           &ConnTDigestTrimmedMeanMethod{source: source},
		tSRevRangeWithArgs:           &ConnTSRevRangeWithArgsMethod{source: source},
		geoHash:                      &ConnGeoHashMethod{source: source},
		zRemRangeByRank:              &ConnZRemRangeByRankMethod{source: source},
		vLinksWithScores:             &ConnVLinksWithScoresMethod{source: source},
		lInsertAfter:                 &ConnLInsertAfterMethod{source: source},
		clusterForget:                &ConnClusterForgetMethod{source: source},
		topKReserveWithOptions:       &ConnTopKReserveWithOptionsMethod{source: source},
		sPublish:                     &ConnSPublishMethod{source: source},
		expire:                       &ConnExpireMethod{source: source},
		aCLSetUser:                   &ConnACLSetUserMethod{source: source},
		bitOpNot:                     &ConnBitOpNotMethod{source: source},
		setXX:                        &ConnSetXXMethod{source: source},
		tSRange:                      &ConnTSRangeMethod{source: source},
		scriptExists:                 &ConnScriptExistsMethod{source: source},
		pubSubChannels:               &ConnPubSubChannelsMethod{source: source},
		tDigestCDF:                   &ConnTDigestCDFMethod{source: source},
		fT_List:                      &ConnFT_ListMethod{source: source},
		strLen:                       &ConnStrLenMethod{source: source},
		lMove:                        &ConnLMoveMethod{source: source},
		tTL:                          &ConnTTLMethod{source: source},
		zInterWithScores:             &ConnZInterWithScoresMethod{source: source},
		incrBy:                       &ConnIncrByMethod{source: source},
		jSONForget:                   &ConnJSONForgetMethod{source: source},
		vAdd:                         &ConnVAddMethod{source: source},
		xReadStreams:                 &ConnXReadStreamsMethod{source: source},
		tSDecrByWithArgs:             &ConnTSDecrByWithArgsMethod{source: source},
		jSONSetMode:                  &ConnJSONSetModeMethod{source: source},
		getDel:                       &ConnGetDelMethod{source: source},
		close:                        &ConnCloseMethod{source: source},
		hExists:                      &ConnHExistsMethod{source: source},
		xDel:                         &ConnXDelMethod{source: source},
		publish:                      &ConnPublishMethod{source: source},
		zRevRangeByScore:             &ConnZRevRangeByScoreMethod{source: source},
		xAck:                         &ConnXAckMethod{source: source},
		cFReserveExpansion:           &ConnCFReserveExpansionMethod{source: source},
		setRange:                     &ConnSetRangeMethod{source: source},
		lRem:                         &ConnLRemMethod{source: source},
		lRange:                       &ConnLRangeMethod{source: source},
		vDim:                         &ConnVDimMethod{source: source},
		zRevRankWithScore:            &ConnZRevRankWithScoreMethod{source: source},
		cMSMergeWithWeight:           &ConnCMSMergeWithWeightMethod{source: source},
		clientUnpause:                &ConnClientUnpauseMethod{source: source},
		tSCreateRule:                 &ConnTSCreateRuleMethod{source: source},
		zRangeWithScores:             &ConnZRangeWithScoresMethod{source: source},
		xLen:                         &ConnXLenMethod{source: source},
		cFReserve:                    &ConnCFReserveMethod{source: source},
		pubSubShardChannels:          &ConnPubSubShardChannelsMethod{source: source},
		functionFlush:                &ConnFunctionFlushMethod{source: source},
		pExpireAt:                    &ConnPExpireAtMethod{source: source},
		clusterDelSlotsRange:         &ConnClusterDelSlotsRangeMethod{source: source},
		bitOpDiff1:                   &ConnBitOpDiff1Method{source: source},
		bFAdd:                        &ConnBFAddMethod{source: source},
		cFCount:                      &ConnCFCountMethod{source: source},
		zAddLT:                       &ConnZAddLTMethod{source: source},
		cFReserveBucketSize:          &ConnCFReserveBucketSizeMethod{source: source},
		hPExpireWithArgs:             &ConnHPExpireWithArgsMethod{source: source},
		vSimWithScores:               &ConnVSimWithScoresMethod{source: source},
		clientUnblockWithError:       &ConnClientUnblockWithErrorMethod{source: source},
		bFInfoExpansion:              &ConnBFInfoExpansionMethod{source: source},
		zMPop:                        &ConnZMPopMethod{source: source},
		bRPopLPush:                   &ConnBRPopLPushMethod{source: source},
		jSONArrIndexWithArgs:         &ConnJSONArrIndexWithArgsMethod{source: source},
		zAddGT:                       &ConnZAddGTMethod{source: source},
		restoreReplace:               &ConnRestoreReplaceMethod{source: source},
		tSInfoWithArgs:               &ConnTSInfoWithArgsMethod{source: source},
		move:                         &ConnMoveMethod{source: source},
		fTCursorRead:                 &ConnFTCursorReadMethod{source: source},
		hPExpireAt:                   &ConnHPExpireAtMethod{source: source},
		sRem:                         &ConnSRemMethod{source: source},
		tDigestMax:                   &ConnTDigestMaxMethod{source: source},
		zDiff:                        &ConnZDiffMethod{source: source},
		hLen:                         &ConnHLenMethod{source: source},
		hPExpireAtWithArgs:           &ConnHPExpireAtWithArgsMethod{source: source},
		configResetStat:              &ConnConfigResetStatMethod{source: source},
		zRank:                        &ConnZRankMethod{source: source},
		set:                          &ConnSetMethod{source: source},
		zAddNX:                       &ConnZAddNXMethod{source: source},
		fTDictDump:                   &ConnFTDictDumpMethod{source: source},
		aCLLogReset:                  &ConnACLLogResetMethod{source: source},
		geoRadiusByMemberStore:       &ConnGeoRadiusByMemberStoreMethod{source: source},
		fTSynUpdate:                  &ConnFTSynUpdateMethod{source: source},
		rename:                       &ConnRenameMethod{source: source},
		xGroupCreateConsumer:         &ConnXGroupCreateConsumerMethod{source: source},
		sUnion:                       &ConnSUnionMethod{source: source},
		zScore:                       &ConnZScoreMethod{source: source},
		tSIncrBy:                     &ConnTSIncrByMethod{source: source},
		zRem:                         &ConnZRemMethod{source: source},
		hSetNX:                       &ConnHSetNXMethod{source: source},
		fTInfo:                       &ConnFTInfoMethod{source: source},
		objectRefCount:               &ConnObjectRefCountMethod{source: source},
		process:                      &ConnProcessMethod{source: source},
		scriptLoad:                   &ConnScriptLoadMethod{source: source},
		functionRestore:              &ConnFunctionRestoreMethod{source: source},
		geoPos:                       &ConnGeoPosMethod{source: source},
		vClearAttributes:             &ConnVClearAttributesMethod{source: source},
		tSGet:                        &ConnTSGetMethod{source: source},
		jSONMGet:                     &ConnJSONMGetMethod{source: source},
		rPush:                        &ConnRPushMethod{source: source},
		sync:                         &ConnSyncMethod{source: source},
		lPos:                         &ConnLPosMethod{source: source},
		zRevRangeByScoreWithScores:   &ConnZRevRangeByScoreWithScoresMethod{source: source},
		tDigestReset:                 &ConnTDigestResetMethod{source: source},
		pFCount:                      &ConnPFCountMethod{source: source},
		cFAddNX:                      &ConnCFAddNXMethod{source: source},
		sDiffStore:                   &ConnSDiffStoreMethod{source: source},
		aCLDelUser:                   &ConnACLDelUserMethod{source: source},
		fTAliasUpdate:                &ConnFTAliasUpdateMethod{source: source},
		eval:                         &ConnEvalMethod{source: source},
		tSMRevRange:                  &ConnTSMRevRangeMethod{source: source},
		jSONClear:                    &ConnJSONClearMethod{source: source},
		txPipelined:                  &ConnTxPipelinedMethod{source: source},
		fTAggregateWithArgs:          &ConnFTAggregateWithArgsMethod{source: source},
		zRangeByLex:                  &ConnZRangeByLexMethod{source: source},
		hDel:                         &ConnHDelMethod{source: source},
		lPushX:                       &ConnLPushXMethod{source: source},
		del:                          &ConnDelMethod{source: source},
		mSet:                         &ConnMSetMethod{source: source},
		sortStore:                    &ConnSortStoreMethod{source: source},
		xInfoGroups:                  &ConnXInfoGroupsMethod{source: source},
		bgRewriteAOF:                 &ConnBgRewriteAOFMethod{source: source},
		xAckDel:                      &ConnXAckDelMethod{source: source},
		tDigestByRank:                &ConnTDigestByRankMethod{source: source},
		tDigestMerge:                 &ConnTDigestMergeMethod{source: source},
		append:                       &ConnAppendMethod{source: source},
		auth:                         &ConnAuthMethod{source: source},
		flushAll:                     &ConnFlushAllMethod{source: source},
		xAdd:                         &ConnXAddMethod{source: source},
		zRevRank:                     &ConnZRevRankMethod{source: source},
		bFCard:                       &ConnBFCardMethod{source: source},
		cFReserveWithArgs:            &ConnCFReserveWithArgsMethod{source: source},
		memoryUsage:                  &ConnMemoryUsageMethod{source: source},
		functionFlushAsync:           &ConnFunctionFlushAsyncMethod{source: source},
		clusterAddSlotsRange:         &ConnClusterAddSlotsRangeMethod{source: source},
		xInfoStream:                  &ConnXInfoStreamMethod{source: source},
		fTSearch:                     &ConnFTSearchMethod{source: source},
		jSONDel:                      &ConnJSONDelMethod{source: source},
		vSetAttr:                     &ConnVSetAttrMethod{source: source},
		pExpire:                      &ConnPExpireMethod{source: source},
		sCard:                        &ConnSCardMethod{source: source},
		vLinks:                       &ConnVLinksMethod{source: source},
		do:                           &ConnDoMethod{source: source},
		geoSearchStore:               &ConnGeoSearchStoreMethod{source: source},
		sAdd:                         &ConnSAddMethod{source: source},
		zRemRangeByLex:               &ConnZRemRangeByLexMethod{source: source},
		jSONGetWithArgs:              &ConnJSONGetWithArgsMethod{source: source},
		xTrimMinIDApproxMode:         &ConnXTrimMinIDApproxModeMethod{source: source},
		tSMGet:                       &ConnTSMGetMethod{source: source},
		incrByFloat:                  &ConnIncrByFloatMethod{source: source},
		hMSet:                        &ConnHMSetMethod{source: source},
		clientID:                     &ConnClientIDMethod{source: source},
		xInfoStreamFull:              &ConnXInfoStreamFullMethod{source: source},
		zRange:                       &ConnZRangeMethod{source: source},
		fCallRo:                      &ConnFCallRoMethod{source: source},
		xGroupCreate:                 &ConnXGroupCreateMethod{source: source},
		geoRadius:                    &ConnGeoRadiusMethod{source: source},
		fTAliasAdd:                   &ConnFTAliasAddMethod{source: source},
		cMSInitByProb:                &ConnCMSInitByProbMethod{source: source},
		decrBy:                       &ConnDecrByMethod{source: source},
		bRPop:                        &ConnBRPopMethod{source: source},
		jSONArrAppend:                &ConnJSONArrAppendMethod{source: source},
		xClaimJustID:                 &ConnXClaimJustIDMethod{source: source},
		topKIncrBy:                   &ConnTopKIncrByMethod{source: source},
		commandList:                  &ConnCommandListMethod{source: source},
		pFMerge:                      &ConnPFMergeMethod{source: source},
		fTExplainCli:                 &ConnFTExplainCliMethod{source: source},
		hSet:                         &ConnHSetMethod{source: source},
		hello:                        &ConnHelloMethod{source: source},
		tSCreateWithArgs:             &ConnTSCreateWithArgsMethod{source: source},
		zRangeByScore:                &ConnZRangeByScoreMethod{source: source},
		pubSubNumPat:                 &ConnPubSubNumPatMethod{source: source},
		tDigestCreate:                &ConnTDigestCreateMethod{source: source},
		clusterSaveConfig:            &ConnClusterSaveConfigMethod{source: source},
		dump:                         &ConnDumpMethod{source: source},
		shutdownSave:                 &ConnShutdownSaveMethod{source: source},
		sMIsMember:                   &ConnSMIsMemberMethod{source: source},
		aCLDryRun:                    &ConnACLDryRunMethod{source: source},
		tSDel:                        &ConnTSDelMethod{source: source},
		fTDictAdd:                    &ConnFTDictAddMethod{source: source},
		hVals:                        &ConnHValsMethod{source: source},
		vSimWithArgs:                 &ConnVSimWithArgsMethod{source: source},
		clusterInfo:                  &ConnClusterInfoMethod{source: source},
		xGroupDestroy:                &ConnXGroupDestroyMethod{source: source},
		scriptKill:                   &ConnScriptKillMethod{source: source},
		wait:                         &ConnWaitMethod{source: source},
		tDigestRevRank:               &ConnTDigestRevRankMethod{source: source},
		hRandFieldWithValues:         &ConnHRandFieldWithValuesMethod{source: source},
		vRem:                         &ConnVRemMethod{source: source},
		tSGetWithArgs:                &ConnTSGetWithArgsMethod{source: source},
		commandGetKeysAndFlags:       &ConnCommandGetKeysAndFlagsMethod{source: source},
		scriptFlush:                  &ConnScriptFlushMethod{source: source},
		configGet:                    &ConnConfigGetMethod{source: source},
		exists:                       &ConnExistsMethod{source: source},
		zRangeArgsWithScores:         &ConnZRangeArgsWithScoresMethod{source: source},
		slowLogGet:                   &ConnSlowLogGetMethod{source: source},
		xInfoConsumers:               &ConnXInfoConsumersMethod{source: source},
		tSMGetWithArgs:               &ConnTSMGetWithArgsMethod{source: source},
		cFScanDump:                   &ConnCFScanDumpMethod{source: source},
		tSMRevRangeWithArgs:          &ConnTSMRevRangeWithArgsMethod{source: source},
		bFMExists:                    &ConnBFMExistsMethod{source: source},
		bFInfoSize:                   &ConnBFInfoSizeMethod{source: source},
		xClaim:                       &ConnXClaimMethod{source: source},
		xTrimMaxLen:                  &ConnXTrimMaxLenMethod{source: source},
		geoRadiusStore:               &ConnGeoRadiusStoreMethod{source: source},
		touch:                        &ConnTouchMethod{source: source},
		functionList:                 &ConnFunctionListMethod{source: source},
		rPopCount:                    &ConnRPopCountMethod{source: source},
		zRangeStore:                  &ConnZRangeStoreMethod{source: source},
		fTConfigGet:                  &ConnFTConfigGetMethod{source: source},
		clusterGetKeysInSlot:         &ConnClusterGetKeysInSlotMethod{source: source},
		pubSubShardNumSub:            &ConnPubSubShardNumSubMethod{source: source},
		clusterMyShardID:             &ConnClusterMyShardIDMethod{source: source},
		fTSpellCheck:                 &ConnFTSpellCheckMethod{source: source},
		clientSetName:                &ConnClientSetNameMethod{source: source},
		cFDel:                        &ConnCFDelMethod{source: source},
		jSONMerge:                    &ConnJSONMergeMethod{source: source},
		lastSave:                     &ConnLastSaveMethod{source: source},
		aCLList:                      &ConnACLListMethod{source: source},
		functionStats:                &ConnFunctionStatsMethod{source: source},
		hKeys:                        &ConnHKeysMethod{source: source},
		xTrimMinIDMode:               &ConnXTrimMinIDModeMethod{source: source},
		get:                          &ConnGetMethod{source: source},
		fTConfigSet:                  &ConnFTConfigSetMethod{source: source},
		zRemRangeByScore:             &ConnZRemRangeByScoreMethod{source: source},
		mSetNX:                       &ConnMSetNXMethod{source: source},
	}
}

type ConnClass struct {
	node.Node
	source                       *v9src.Conn
	bFMAdd                       data.Method
	tSIncrByWithArgs             data.Method
	cMSIncrBy                    data.Method
	rename                       data.Method
	tDigestReset                 data.Method
	jSONGet                      data.Method
	bitField                     data.Method
	process                      data.Method
	vAdd                         data.Method
	functionRestore              data.Method
	bFLoadChunk                  data.Method
	zUnion                       data.Method
	cFScanDump                   data.Method
	zRevRangeByScore             data.Method
	waitAOF                      data.Method
	zDiffWithScores              data.Method
	functionDump                 data.Method
	bitPosSpan                   data.Method
	getDel                       data.Method
	hKeys                        data.Method
	getRange                     data.Method
	zScan                        data.Method
	bFExists                     data.Method
	fTAggregateWithArgs          data.Method
	tSDel                        data.Method
	hPersist                     data.Method
	sScan                        data.Method
	tSDeleteRule                 data.Method
	jSONToggle                   data.Method
	functionLoadReplace          data.Method
	clusterSlots                 data.Method
	vSim                         data.Method
	geoSearchStore               data.Method
	topKReserveWithOptions       data.Method
	rPush                        data.Method
	sMove                        data.Method
	hScanNoValues                data.Method
	hPTTL                        data.Method
	unlink                       data.Method
	pExpire                      data.Method
	pubSubNumSub                 data.Method
	xAutoClaimJustID             data.Method
	setBit                       data.Method
	tDigestMin                   data.Method
	cMSQuery                     data.Method
	cFInsert                     data.Method
	zRemRangeByLex               data.Method
	tDigestAdd                   data.Method
	xRevRange                    data.Method
	bFCard                       data.Method
	fTTagVals                    data.Method
	zInterCard                   data.Method
	tSMRevRange                  data.Method
	bLPop                        data.Method
	keys                         data.Method
	sPublish                     data.Method
	topKList                     data.Method
	zRevRange                    data.Method
	fTAliasDel                   data.Method
	hSetEX                       data.Method
	bLMPop                       data.Method
	topKQuery                    data.Method
	objectIdleTime               data.Method
	lPush                        data.Method
	lPos                         data.Method
	clusterMyID                  data.Method
	infoMap                      data.Method
	aCLCat                       data.Method
	zRangeByScore                data.Method
	vClearAttributes             data.Method
	commandGetKeysAndFlags       data.Method
	tSAddWithArgs                data.Method
	lPop                         data.Method
	persist                      data.Method
	zRemRangeByRank              data.Method
	get                          data.Method
	functionStats                data.Method
	topKAdd                      data.Method
	tSInfo                       data.Method
	close                        data.Method
	tSMRange                     data.Method
	vLinksWithScores             data.Method
	clientUnblock                data.Method
	jSONType                     data.Method
	flushAllAsync                data.Method
	bFInfoSize                   data.Method
	xInfoConsumers               data.Method
	aCLLogReset                  data.Method
	fTDictDel                    data.Method
	fTAlter                      data.Method
	clientSetName                data.Method
	tSDecrByWithArgs             data.Method
	sortInterfaces               data.Method
	tDigestTrimmedMean           data.Method
	bitOpXor                     data.Method
	getBit                       data.Method
	hExpireAtWithArgs            data.Method
	dBSize                       data.Method
	jSONClear                    data.Method
	pubSubShardNumSub            data.Method
	tDigestByRank                data.Method
	sUnionStore                  data.Method
	zPopMax                      data.Method
	hStrLen                      data.Method
	pubSubNumPat                 data.Method
	monitor                      data.Method
	functionDelete               data.Method
	bitOpOr                      data.Method
	hIncrBy                      data.Method
	mGet                         data.Method
	shutdownNoSave               data.Method
	objectEncoding               data.Method
	zAddLT                       data.Method
	fTSearchWithArgs             data.Method
	hGet                         data.Method
	zRevRank                     data.Method
	hPExpireTime                 data.Method
	fT_List                      data.Method
	objectFreq                   data.Method
	hSetNX                       data.Method
	clusterForget                data.Method
	clusterNodes                 data.Method
	bFInsert                     data.Method
	scriptKill                   data.Method
	clusterCountFailureReports   data.Method
	sortStore                    data.Method
	bRPop                        data.Method
	hGetAll                      data.Method
	pExpireTime                  data.Method
	bitOpDiff                    data.Method
	jSONDel                      data.Method
	info                         data.Method
	zMScore                      data.Method
	expireXX                     data.Method
	cFReserveExpansion           data.Method
	vRem                         data.Method
	sRem                         data.Method
	vSimWithScores               data.Method
	xGroupDestroy                data.Method
	bFInfoArg                    data.Method
	hDel                         data.Method
	jSONObjLen                   data.Method
	bitFieldRO                   data.Method
	hPExpireAtWithArgs           data.Method
	expireNX                     data.Method
	zAddGT                       data.Method
	tDigestQuantile              data.Method
	xGroupCreate                 data.Method
	aCLDryRun                    data.Method
	pExpireAt                    data.Method
	bZPopMax                     data.Method
	sIsMember                    data.Method
	setNX                        data.Method
	jSONArrAppend                data.Method
	clusterShards                data.Method
	fTSynUpdateWithArgs          data.Method
	shutdown                     data.Method
	hMSet                        data.Method
	xGroupCreateMkStream         data.Method
	zAddArgs                     data.Method
	xClaim                       data.Method
	xTrimMaxLen                  data.Method
	clusterAddSlots              data.Method
	bitOpDiff1                   data.Method
	save                         data.Method
	sMembersMap                  data.Method
	xAckDel                      data.Method
	clientKill                   data.Method
	vSetAttr                     data.Method
	clientUnblockWithError       data.Method
	setEx                        data.Method
	zRangeArgs                   data.Method
	sDiffStore                   data.Method
	do                           data.Method
	migrate                      data.Method
	scriptExists                 data.Method
	hSetEXWithArgs               data.Method
	getSet                       data.Method
	fTDropIndex                  data.Method
	aCLLog                       data.Method
	tDigestByRevRank             data.Method
	clusterDelSlotsRange         data.Method
	fTExplainWithArgs            data.Method
	decr                         data.Method
	clusterFailover              data.Method
	mSet                         data.Method
	zRangeArgsWithScores         data.Method
	incrByFloat                  data.Method
	bFInfoCapacity               data.Method
	zRem                         data.Method
	clientID                     data.Method
	tSIncrBy                     data.Method
	fTExplain                    data.Method
	fTSynUpdate                  data.Method
	tSInfoWithArgs               data.Method
	aCLList                      data.Method
	functionFlush                data.Method
	copy                         data.Method
	tSCreateWithArgs             data.Method
	clusterInfo                  data.Method
	cFMExists                    data.Method
	jSONDebugMemory              data.Method
	tSCreateRule                 data.Method
	sInterCard                   data.Method
	setRange                     data.Method
	tTL                          data.Method
	xTrimMaxLenApprox            data.Method
	zInterWithScores             data.Method
	pFCount                      data.Method
	functionLoad                 data.Method
	scriptLoad                   data.Method
	readOnly                     data.Method
	zCard                        data.Method
	pipelined                    data.Method
	vInfo                        data.Method
	cFReserveWithArgs            data.Method
	cMSMergeWithWeight           data.Method
	vRandMember                  data.Method
	clusterResetHard             data.Method
	tSRevRangeWithArgs           data.Method
	geoRadius                    data.Method
	xTrimMinIDApprox             data.Method
	jSONArrPop                   data.Method
	expireAt                     data.Method
	tSDecrBy                     data.Method
	evalRO                       data.Method
	pipeline                     data.Method
	setArgs                      data.Method
	zRandMember                  data.Method
	hPExpireAt                   data.Method
	hPExpireWithArgs             data.Method
	cFAddNX                      data.Method
	lMPop                        data.Method
	xRange                       data.Method
	jSONArrTrimWithArgs          data.Method
	lMove                        data.Method
	zAddNX                       data.Method
	fTCursorRead                 data.Method
	authACL                      data.Method
	lInsert                      data.Method
	hGetEX                       data.Method
	jSONNumIncrBy                data.Method
	geoAdd                       data.Method
	jSONSet                      data.Method
	cMSInitByProb                data.Method
	xReadStreams                 data.Method
	hRandFieldWithValues         data.Method
	setXX                        data.Method
	clusterDelSlots              data.Method
	hExpireWithArgs              data.Method
	pubSubShardChannels          data.Method
	vCard                        data.Method
	topKIncrBy                   data.Method
	sPop                         data.Method
	hPExpire                     data.Method
	xAck                         data.Method
	hLen                         data.Method
	pFAdd                        data.Method
	configGet                    data.Method
	moduleLoadex                 data.Method
	clusterMeet                  data.Method
	sRandMember                  data.Method
	functionKill                 data.Method
	lPushX                       data.Method
	wait                         data.Method
	geoRadiusByMember            data.Method
	memoryUsage                  data.Method
	xAdd                         data.Method
	xRangeN                      data.Method
	cFLoadChunk                  data.Method
	tSMGet                       data.Method
	cMSInfo                      data.Method
	tSRange                      data.Method
	xTrimMaxLenMode              data.Method
	scanType                     data.Method
	geoPos                       data.Method
	append                       data.Method
	tSGet                        data.Method
	sMIsMember                   data.Method
	aCLDelUser                   data.Method
	strLen                       data.Method
	zInter                       data.Method
	tDigestRevRank               data.Method
	fTAliasUpdate                data.Method
	pTTL                         data.Method
	zInterStore                  data.Method
	exists                       data.Method
	hTTL                         data.Method
	publish                      data.Method
	jSONMerge                    data.Method
	xDelEx                       data.Method
	xGroupDelConsumer            data.Method
	jSONForget                   data.Method
	move                         data.Method
	hIncrByFloat                 data.Method
	configSet                    data.Method
	restoreReplace               data.Method
	del                          data.Method
	lRange                       data.Method
	zUnionStore                  data.Method
	tSMAdd                       data.Method
	jSONMGet                     data.Method
	zRangeByScoreWithScores      data.Method
	sCard                        data.Method
	fTDictAdd                    data.Method
	bFInfo                       data.Method
	clusterLinks                 data.Method
	hRandField                   data.Method
	cFReserveBucketSize          data.Method
	jSONArrLen                   data.Method
	cFAdd                        data.Method
	sortRO                       data.Method
	xPendingExt                  data.Method
	hMGet                        data.Method
	expire                       data.Method
	tDigestRank                  data.Method
	getEx                        data.Method
	lTrim                        data.Method
	zRange                       data.Method
	vSimWithArgs                 data.Method
	fCall                        data.Method
	fTAliasAdd                   data.Method
	fTSpellCheck                 data.Method
	readWrite                    data.Method
	xRevRangeN                   data.Method
	fTConfigSet                  data.Method
	zAddArgsIncr                 data.Method
	hScan                        data.Method
	clusterGetKeysInSlot         data.Method
	flushAll                     data.Method
	auth                         data.Method
	jSONArrIndexWithArgs         data.Method
	cMSInitByDim                 data.Method
	zDiff                        data.Method
	sInter                       data.Method
	tDigestCreate                data.Method
	tSQueryIndex                 data.Method
	jSONMSet                     data.Method
	clusterSlaves                data.Method
	txPipeline                   data.Method
	hVals                        data.Method
	addHook                      data.Method
	xTrimMinIDApproxMode         data.Method
	hExpire                      data.Method
	shutdownSave                 data.Method
	clusterSaveConfig            data.Method
	randomKey                    data.Method
	sAdd                         data.Method
	tSCreateRuleWithArgs         data.Method
	sort                         data.Method
	bFMExists                    data.Method
	slowLogGet                   data.Method
	lPosCount                    data.Method
	txPipelined                  data.Method
	incrBy                       data.Method
	hExpireAt                    data.Method
	fTSearch                     data.Method
	sPopN                        data.Method
	xReadGroup                   data.Method
	zIncrBy                      data.Method
	lLen                         data.Method
	bFReserveExpansion           data.Method
	jSONArrTrim                  data.Method
	topKInfo                     data.Method
	flushDB                      data.Method
	jSONArrIndex                 data.Method
	zRevRangeByLex               data.Method
	bFReserveNonScaling          data.Method
	clientKillByFilter           data.Method
	touch                        data.Method
	tSMRevRangeWithArgs          data.Method
	zRevRangeWithScores          data.Method
	bFScanDump                   data.Method
	clusterKeySlot               data.Method
	tSAdd                        data.Method
	pFMerge                      data.Method
	tSCreate                     data.Method
	ping                         data.Method
	evalShaRO                    data.Method
	functionList                 data.Method
	cFInsertNX                   data.Method
	geoRadiusStore               data.Method
	_select                      data.Method
	fTDropIndexWithArgs          data.Method
	clientPause                  data.Method
	tDigestMax                   data.Method
	lInsertAfter                 data.Method
	zRemRangeByScore             data.Method
	hello                        data.Method
	aCLSetUser                   data.Method
	dump                         data.Method
	lPopCount                    data.Method
	topKListWithCount            data.Method
	cFDel                        data.Method
	zRangeWithScores             data.Method
	vGetAttr                     data.Method
	xRead                        data.Method
	bFInfoItems                  data.Method
	xTrimMinIDMode               data.Method
	configRewrite                data.Method
	zRangeStore                  data.Method
	zPopMin                      data.Method
	geoDist                      data.Method
	xTrimMaxLenApproxMode        data.Method
	topKCount                    data.Method
	lSet                         data.Method
	tSRevRange                   data.Method
	aCLCatArgs                   data.Method
	xInfoGroups                  data.Method
	fTSynDump                    data.Method
	expireLT                     data.Method
	xGroupCreateConsumer         data.Method
	clusterCountKeysInSlot       data.Method
	sMembers                     data.Method
	geoHash                      data.Method
	xPending                     data.Method
	zCount                       data.Method
	xTrimMinID                   data.Method
	bitOpOne                     data.Method
	tSGetWithArgs                data.Method
	xClaimJustID                 data.Method
	set                          data.Method
	time                         data.Method
	scan                         data.Method
	clusterReplicate             data.Method
	fTCursorDel                  data.Method
	cMSMerge                     data.Method
	commandList                  data.Method
	clientInfo                   data.Method
	zAddXX                       data.Method
	cFCount                      data.Method
	sUnion                       data.Method
	fTInfo                       data.Method
	renameNX                     data.Method
	tSAlter                      data.Method
	zRevRankWithScore            data.Method
	jSONStrLen                   data.Method
	clusterResetSoft             data.Method
	mSetNX                       data.Method
	bitCount                     data.Method
	sRandMemberN                 data.Method
	fTSpellCheckWithArgs         data.Method
	clientGetName                data.Method
	zMPop                        data.Method
	xInfoStreamFull              data.Method
	fTConfigGet                  data.Method
	geoRadiusByMemberStore       data.Method
	zAdd                         data.Method
	bLMove                       data.Method
	xDel                         data.Method
	clientUnpause                data.Method
	incr                         data.Method
	sync                         data.Method
	xGroupSetID                  data.Method
	xAutoClaim                   data.Method
	jSONArrInsert                data.Method
	string                       data.Method
	_type                        data.Method
	fTAggregate                  data.Method
	jSONStrAppend                data.Method
	lastSave                     data.Method
	clusterMyShardID             data.Method
	bRPopLPush                   data.Method
	fCallRo                      data.Method
	commandGetKeys               data.Method
	bFInfoExpansion              data.Method
	bitOpAndOr                   data.Method
	zRankWithScore               data.Method
	bFInfoFilters                data.Method
	expireTime                   data.Method
	hGetEXWithArgs               data.Method
	eval                         data.Method
	lIndex                       data.Method
	jSONMSetArgs                 data.Method
	hSet                         data.Method
	xInfoStream                  data.Method
	slaveOf                      data.Method
	restore                      data.Method
	sDiff                        data.Method
	jSONSetMode                  data.Method
	configResetStat              data.Method
	rPop                         data.Method
	topKReserve                  data.Method
	cFInfo                       data.Method
	geoSearch                    data.Method
	vRandMemberCount             data.Method
	cFExists                     data.Method
	expireGT                     data.Method
	flushDBAsync                 data.Method
	zDiffStore                   data.Method
	bitOpAnd                     data.Method
	tSMRangeWithArgs             data.Method
	vAddWithArgs                 data.Method
	functionFlushAsync           data.Method
	zRank                        data.Method
	bgSave                       data.Method
	hGetDel                      data.Method
	quit                         data.Method
	clusterAddSlotsRange         data.Method
	objectRefCount               data.Method
	hExpireTime                  data.Method
	lInsertBefore                data.Method
	swapDB                       data.Method
	bitOpNot                     data.Method
	zRangeByLex                  data.Method
	rPopLPush                    data.Method
	clientList                   data.Method
	tDigestMerge                 data.Method
	bitPos                       data.Method
	vEmb                         data.Method
	lCS                          data.Method
	bFAdd                        data.Method
	zLexCount                    data.Method
	zRandMemberWithScores        data.Method
	jSONGetWithArgs              data.Method
	rPushX                       data.Method
	clientSetInfo                data.Method
	debugObject                  data.Method
	tSMGetWithArgs               data.Method
	decrBy                       data.Method
	fTExplainCli                 data.Method
	vSimWithArgsWithScores       data.Method
	geoSearchLocation            data.Method
	tDigestInfo                  data.Method
	fTDictDump                   data.Method
	scriptFlush                  data.Method
	bFReserveWithArgs            data.Method
	bZMPop                       data.Method
	vDim                         data.Method
	hExists                      data.Method
	bgRewriteAOF                 data.Method
	evalSha                      data.Method
	bFReserve                    data.Method
	tSRangeWithArgs              data.Method
	jSONObjKeys                  data.Method
	vLinks                       data.Method
	sInterStore                  data.Method
	cFReserveMaxIterations       data.Method
	cFReserve                    data.Method
	bZPopMin                     data.Method
	tDigestCDF                   data.Method
	zRevRangeByScoreWithScores   data.Method
	command                      data.Method
	rPopCount                    data.Method
	zUnionWithScores             data.Method
	echo                         data.Method
	lRem                         data.Method
	xLen                         data.Method
	fTCreate                     data.Method
	pubSubChannels               data.Method
	zScore                       data.Method
	tDigestCreateWithCompression data.Method
}

func (s *ConnClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewConnClassFrom(&v9src.Conn{}), ctx.CreateBaseContext()), nil
}

func (s *ConnClass) GetName() string         { return "redis\\Conn" }
func (s *ConnClass) GetExtend() *string      { return nil }
func (s *ConnClass) GetImplements() []string { return nil }
func (s *ConnClass) AsString() string        { return "Conn{}" }
func (s *ConnClass) GetSource() any          { return s.source }
func (s *ConnClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "hIncrByFloat":
		return s.hIncrByFloat, true
	case "tSIncrBy":
		return s.tSIncrBy, true
	case "zDiff":
		return s.zDiff, true
	case "lPopCount":
		return s.lPopCount, true
	case "sMIsMember":
		return s.sMIsMember, true
	case "setRange":
		return s.setRange, true
	case "tSGetWithArgs":
		return s.tSGetWithArgs, true
	case "jSONSet":
		return s.jSONSet, true
	case "jSONArrIndexWithArgs":
		return s.jSONArrIndexWithArgs, true
	case "clusterMyShardID":
		return s.clusterMyShardID, true
	case "hPTTL":
		return s.hPTTL, true
	case "fTDictDel":
		return s.fTDictDel, true
	case "clusterLinks":
		return s.clusterLinks, true
	case "expireXX":
		return s.expireXX, true
	case "ping":
		return s.ping, true
	case "functionDump":
		return s.functionDump, true
	case "jSONDebugMemory":
		return s.jSONDebugMemory, true
	case "tDigestQuantile":
		return s.tDigestQuantile, true
	case "clusterCountKeysInSlot":
		return s.clusterCountKeysInSlot, true
	case "command":
		return s.command, true
	case "hPExpireTime":
		return s.hPExpireTime, true
	case "getRange":
		return s.getRange, true
	case "tDigestCreateWithCompression":
		return s.tDigestCreateWithCompression, true
	case "geoSearch":
		return s.geoSearch, true
	case "clusterSlaves":
		return s.clusterSlaves, true
	case "hExists":
		return s.hExists, true
	case "sRandMemberN":
		return s.sRandMemberN, true
	case "topKReserve":
		return s.topKReserve, true
	case "topKReserveWithOptions":
		return s.topKReserveWithOptions, true
	case "xRevRangeN":
		return s.xRevRangeN, true
	case "bitFieldRO":
		return s.bitFieldRO, true
	case "tSDeleteRule":
		return s.tSDeleteRule, true
	case "xAutoClaim":
		return s.xAutoClaim, true
	case "zCount":
		return s.zCount, true
	case "memoryUsage":
		return s.memoryUsage, true
	case "bitOpOr":
		return s.bitOpOr, true
	case "fTCursorDel":
		return s.fTCursorDel, true
	case "tSMGetWithArgs":
		return s.tSMGetWithArgs, true
	case "xTrimMaxLen":
		return s.xTrimMaxLen, true
	case "cFScanDump":
		return s.cFScanDump, true
	case "jSONStrAppend":
		return s.jSONStrAppend, true
	case "bFInfoArg":
		return s.bFInfoArg, true
	case "echo":
		return s.echo, true
	case "vGetAttr":
		return s.vGetAttr, true
	case "scan":
		return s.scan, true
	case "hRandFieldWithValues":
		return s.hRandFieldWithValues, true
	case "sRem":
		return s.sRem, true
	case "configRewrite":
		return s.configRewrite, true
	case "zRank":
		return s.zRank, true
	case "cFReserveExpansion":
		return s.cFReserveExpansion, true
	case "fTAlter":
		return s.fTAlter, true
	case "zRankWithScore":
		return s.zRankWithScore, true
	case "cFCount":
		return s.cFCount, true
	case "bFLoadChunk":
		return s.bFLoadChunk, true
	case "xTrimMinIDMode":
		return s.xTrimMinIDMode, true
	case "clientGetName":
		return s.clientGetName, true
	case "zRem":
		return s.zRem, true
	case "clusterNodes":
		return s.clusterNodes, true
	case "tSAdd":
		return s.tSAdd, true
	case "expireTime":
		return s.expireTime, true
	case "tSIncrByWithArgs":
		return s.tSIncrByWithArgs, true
	case "migrate":
		return s.migrate, true
	case "vLinksWithScores":
		return s.vLinksWithScores, true
	case "zRangeWithScores":
		return s.zRangeWithScores, true
	case "addHook":
		return s.addHook, true
	case "touch":
		return s.touch, true
	case "zUnion":
		return s.zUnion, true
	case "clientInfo":
		return s.clientInfo, true
	case "vRandMemberCount":
		return s.vRandMemberCount, true
	case "geoSearchStore":
		return s.geoSearchStore, true
	case "fTDropIndexWithArgs":
		return s.fTDropIndexWithArgs, true
	case "zRangeArgs":
		return s.zRangeArgs, true
	case "fTAliasAdd":
		return s.fTAliasAdd, true
	case "vClearAttributes":
		return s.vClearAttributes, true
	case "pipeline":
		return s.pipeline, true
	case "fTInfo":
		return s.fTInfo, true
	case "tDigestByRevRank":
		return s.tDigestByRevRank, true
	case "hSetEXWithArgs":
		return s.hSetEXWithArgs, true
	case "fTAliasUpdate":
		return s.fTAliasUpdate, true
	case "fCallRo":
		return s.fCallRo, true
	case "bFReserveNonScaling":
		return s.bFReserveNonScaling, true
	case "jSONArrLen":
		return s.jSONArrLen, true
	case "sMove":
		return s.sMove, true
	case "fTCreate":
		return s.fTCreate, true
	case "tSDecrBy":
		return s.tSDecrBy, true
	case "fTExplainWithArgs":
		return s.fTExplainWithArgs, true
	case "clusterReplicate":
		return s.clusterReplicate, true
	case "zScore":
		return s.zScore, true
	case "expireGT":
		return s.expireGT, true
	case "bFInfoFilters":
		return s.bFInfoFilters, true
	case "hExpireTime":
		return s.hExpireTime, true
	case "expireNX":
		return s.expireNX, true
	case "tSInfoWithArgs":
		return s.tSInfoWithArgs, true
	case "txPipelined":
		return s.txPipelined, true
	case "jSONMerge":
		return s.jSONMerge, true
	case "mSetNX":
		return s.mSetNX, true
	case "sRandMember":
		return s.sRandMember, true
	case "sMembers":
		return s.sMembers, true
	case "bFMExists":
		return s.bFMExists, true
	case "select":
		return s._select, true
	case "getEx":
		return s.getEx, true
	case "zAddArgsIncr":
		return s.zAddArgsIncr, true
	case "close":
		return s.close, true
	case "clientSetInfo":
		return s.clientSetInfo, true
	case "fTSpellCheck":
		return s.fTSpellCheck, true
	case "tDigestReset":
		return s.tDigestReset, true
	case "tSDel":
		return s.tSDel, true
	case "expireLT":
		return s.expireLT, true
	case "aCLLog":
		return s.aCLLog, true
	case "monitor":
		return s.monitor, true
	case "wait":
		return s.wait, true
	case "clientKill":
		return s.clientKill, true
	case "setArgs":
		return s.setArgs, true
	case "bFInfoItems":
		return s.bFInfoItems, true
	case "keys":
		return s.keys, true
	case "jSONMGet":
		return s.jSONMGet, true
	case "hDel":
		return s.hDel, true
	case "tSDecrByWithArgs":
		return s.tSDecrByWithArgs, true
	case "cFLoadChunk":
		return s.cFLoadChunk, true
	case "clientID":
		return s.clientID, true
	case "jSONNumIncrBy":
		return s.jSONNumIncrBy, true
	case "tDigestMerge":
		return s.tDigestMerge, true
	case "tSQueryIndex":
		return s.tSQueryIndex, true
	case "objectIdleTime":
		return s.objectIdleTime, true
	case "dump":
		return s.dump, true
	case "fTDictDump":
		return s.fTDictDump, true
	case "lTrim":
		return s.lTrim, true
	case "tDigestCDF":
		return s.tDigestCDF, true
	case "cFInfo":
		return s.cFInfo, true
	case "shutdownNoSave":
		return s.shutdownNoSave, true
	case "topKListWithCount":
		return s.topKListWithCount, true
	case "vSetAttr":
		return s.vSetAttr, true
	case "clientUnblockWithError":
		return s.clientUnblockWithError, true
	case "sPopN":
		return s.sPopN, true
	case "expireAt":
		return s.expireAt, true
	case "restore":
		return s.restore, true
	case "bFMAdd":
		return s.bFMAdd, true
	case "clientUnpause":
		return s.clientUnpause, true
	case "bLMPop":
		return s.bLMPop, true
	case "lPos":
		return s.lPos, true
	case "sAdd":
		return s.sAdd, true
	case "vInfo":
		return s.vInfo, true
	case "sortInterfaces":
		return s.sortInterfaces, true
	case "jSONForget":
		return s.jSONForget, true
	case "lLen":
		return s.lLen, true
	case "xGroupCreate":
		return s.xGroupCreate, true
	case "zRandMember":
		return s.zRandMember, true
	case "tSCreate":
		return s.tSCreate, true
	case "pExpireTime":
		return s.pExpireTime, true
	case "bFCard":
		return s.bFCard, true
	case "hExpireAt":
		return s.hExpireAt, true
	case "mSet":
		return s.mSet, true
	case "vRem":
		return s.vRem, true
	case "clusterAddSlots":
		return s.clusterAddSlots, true
	case "clusterResetSoft":
		return s.clusterResetSoft, true
	case "bFInfoCapacity":
		return s.bFInfoCapacity, true
	case "fTSynDump":
		return s.fTSynDump, true
	case "functionLoad":
		return s.functionLoad, true
	case "scriptLoad":
		return s.scriptLoad, true
	case "bLPop":
		return s.bLPop, true
	case "functionRestore":
		return s.functionRestore, true
	case "xInfoStreamFull":
		return s.xInfoStreamFull, true
	case "fTSearch":
		return s.fTSearch, true
	case "vSim":
		return s.vSim, true
	case "append":
		return s.append, true
	case "zInterWithScores":
		return s.zInterWithScores, true
	case "pFMerge":
		return s.pFMerge, true
	case "cFAdd":
		return s.cFAdd, true
	case "tSAlter":
		return s.tSAlter, true
	case "functionStats":
		return s.functionStats, true
	case "bFScanDump":
		return s.bFScanDump, true
	case "tSCreateRuleWithArgs":
		return s.tSCreateRuleWithArgs, true
	case "lastSave":
		return s.lastSave, true
	case "pubSubShardNumSub":
		return s.pubSubShardNumSub, true
	case "jSONToggle":
		return s.jSONToggle, true
	case "getBit":
		return s.getBit, true
	case "sUnionStore":
		return s.sUnionStore, true
	case "bZMPop":
		return s.bZMPop, true
	case "fTDropIndex":
		return s.fTDropIndex, true
	case "hMGet":
		return s.hMGet, true
	case "configGet":
		return s.configGet, true
	case "shutdown":
		return s.shutdown, true
	case "sync":
		return s.sync, true
	case "lInsertAfter":
		return s.lInsertAfter, true
	case "sCard":
		return s.sCard, true
	case "lMove":
		return s.lMove, true
	case "rPop":
		return s.rPop, true
	case "xReadStreams":
		return s.xReadStreams, true
	case "pipelined":
		return s.pipelined, true
	case "zRangeByScore":
		return s.zRangeByScore, true
	case "aCLLogReset":
		return s.aCLLogReset, true
	case "cFReserve":
		return s.cFReserve, true
	case "hSet":
		return s.hSet, true
	case "sMembersMap":
		return s.sMembersMap, true
	case "publish":
		return s.publish, true
	case "setNX":
		return s.setNX, true
	case "xPendingExt":
		return s.xPendingExt, true
	case "hRandField":
		return s.hRandField, true
	case "mGet":
		return s.mGet, true
	case "zDiffStore":
		return s.zDiffStore, true
	case "jSONType":
		return s.jSONType, true
	case "xReadGroup":
		return s.xReadGroup, true
	case "hello":
		return s.hello, true
	case "clientList":
		return s.clientList, true
	case "readWrite":
		return s.readWrite, true
	case "xClaimJustID":
		return s.xClaimJustID, true
	case "xDelEx":
		return s.xDelEx, true
	case "tSRevRange":
		return s.tSRevRange, true
	case "zAddLT":
		return s.zAddLT, true
	case "clusterMeet":
		return s.clusterMeet, true
	case "jSONArrPop":
		return s.jSONArrPop, true
	case "vAddWithArgs":
		return s.vAddWithArgs, true
	case "jSONSetMode":
		return s.jSONSetMode, true
	case "zRemRangeByRank":
		return s.zRemRangeByRank, true
	case "xTrimMinIDApprox":
		return s.xTrimMinIDApprox, true
	case "xGroupCreateConsumer":
		return s.xGroupCreateConsumer, true
	case "pTTL":
		return s.pTTL, true
	case "clusterForget":
		return s.clusterForget, true
	case "flushDBAsync":
		return s.flushDBAsync, true
	case "jSONClear":
		return s.jSONClear, true
	case "zLexCount":
		return s.zLexCount, true
	case "topKAdd":
		return s.topKAdd, true
	case "objectEncoding":
		return s.objectEncoding, true
	case "tSMRange":
		return s.tSMRange, true
	case "functionKill":
		return s.functionKill, true
	case "jSONArrTrimWithArgs":
		return s.jSONArrTrimWithArgs, true
	case "save":
		return s.save, true
	case "zInterCard":
		return s.zInterCard, true
	case "xTrimMaxLenApprox":
		return s.xTrimMaxLenApprox, true
	case "clusterShards":
		return s.clusterShards, true
	case "rPushX":
		return s.rPushX, true
	case "functionList":
		return s.functionList, true
	case "zPopMin":
		return s.zPopMin, true
	case "persist":
		return s.persist, true
	case "bitPos":
		return s.bitPos, true
	case "hPersist":
		return s.hPersist, true
	case "tSAddWithArgs":
		return s.tSAddWithArgs, true
	case "zAddXX":
		return s.zAddXX, true
	case "geoHash":
		return s.geoHash, true
	case "tDigestMin":
		return s.tDigestMin, true
	case "jSONMSetArgs":
		return s.jSONMSetArgs, true
	case "cMSInitByProb":
		return s.cMSInitByProb, true
	case "hPExpire":
		return s.hPExpire, true
	case "xInfoGroups":
		return s.xInfoGroups, true
	case "zScan":
		return s.zScan, true
	case "infoMap":
		return s.infoMap, true
	case "sortStore":
		return s.sortStore, true
	case "tSCreateWithArgs":
		return s.tSCreateWithArgs, true
	case "configResetStat":
		return s.configResetStat, true
	case "clusterSaveConfig":
		return s.clusterSaveConfig, true
	case "zRandMemberWithScores":
		return s.zRandMemberWithScores, true
	case "clusterResetHard":
		return s.clusterResetHard, true
	case "aCLDelUser":
		return s.aCLDelUser, true
	case "fTCursorRead":
		return s.fTCursorRead, true
	case "tDigestByRank":
		return s.tDigestByRank, true
	case "scriptFlush":
		return s.scriptFlush, true
	case "zRemRangeByLex":
		return s.zRemRangeByLex, true
	case "zAdd":
		return s.zAdd, true
	case "jSONDel":
		return s.jSONDel, true
	case "zRange":
		return s.zRange, true
	case "rename":
		return s.rename, true
	case "do":
		return s.do, true
	case "pubSubChannels":
		return s.pubSubChannels, true
	case "flushDB":
		return s.flushDB, true
	case "bitOpOne":
		return s.bitOpOne, true
	case "hGet":
		return s.hGet, true
	case "zMScore":
		return s.zMScore, true
	case "zInterStore":
		return s.zInterStore, true
	case "incr":
		return s.incr, true
	case "clientUnblock":
		return s.clientUnblock, true
	case "evalRO":
		return s.evalRO, true
	case "cFAddNX":
		return s.cFAddNX, true
	case "tSMAdd":
		return s.tSMAdd, true
	case "sInterStore":
		return s.sInterStore, true
	case "functionDelete":
		return s.functionDelete, true
	case "hKeys":
		return s.hKeys, true
	case "geoPos":
		return s.geoPos, true
	case "process":
		return s.process, true
	case "tSRangeWithArgs":
		return s.tSRangeWithArgs, true
	case "commandList":
		return s.commandList, true
	case "vLinks":
		return s.vLinks, true
	case "copy":
		return s.copy, true
	case "pubSubNumSub":
		return s.pubSubNumSub, true
	case "geoRadiusByMemberStore":
		return s.geoRadiusByMemberStore, true
	case "zRangeStore":
		return s.zRangeStore, true
	case "bitOpNot":
		return s.bitOpNot, true
	case "info":
		return s.info, true
	case "moduleLoadex":
		return s.moduleLoadex, true
	case "pFAdd":
		return s.pFAdd, true
	case "bitOpXor":
		return s.bitOpXor, true
	case "move":
		return s.move, true
	case "xPending":
		return s.xPending, true
	case "fTExplainCli":
		return s.fTExplainCli, true
	case "topKIncrBy":
		return s.topKIncrBy, true
	case "flushAllAsync":
		return s.flushAllAsync, true
	case "vSimWithArgs":
		return s.vSimWithArgs, true
	case "debugObject":
		return s.debugObject, true
	case "hSetNX":
		return s.hSetNX, true
	case "pExpire":
		return s.pExpire, true
	case "vAdd":
		return s.vAdd, true
	case "aCLDryRun":
		return s.aCLDryRun, true
	case "tSMRevRange":
		return s.tSMRevRange, true
	case "fTAggregate":
		return s.fTAggregate, true
	case "zRangeArgsWithScores":
		return s.zRangeArgsWithScores, true
	case "bFReserveWithArgs":
		return s.bFReserveWithArgs, true
	case "lRange":
		return s.lRange, true
	case "hGetEXWithArgs":
		return s.hGetEXWithArgs, true
	case "string":
		return s.string, true
	case "restoreReplace":
		return s.restoreReplace, true
	case "zAddNX":
		return s.zAddNX, true
	case "tSRange":
		return s.tSRange, true
	case "functionFlush":
		return s.functionFlush, true
	case "tDigestRank":
		return s.tDigestRank, true
	case "time":
		return s.time, true
	case "clusterCountFailureReports":
		return s.clusterCountFailureReports, true
	case "pFCount":
		return s.pFCount, true
	case "zInter":
		return s.zInter, true
	case "setBit":
		return s.setBit, true
	case "functionLoadReplace":
		return s.functionLoadReplace, true
	case "cMSIncrBy":
		return s.cMSIncrBy, true
	case "zRevRangeByScore":
		return s.zRevRangeByScore, true
	case "cFReserveWithArgs":
		return s.cFReserveWithArgs, true
	case "waitAOF":
		return s.waitAOF, true
	case "readOnly":
		return s.readOnly, true
	case "geoAdd":
		return s.geoAdd, true
	case "sPublish":
		return s.sPublish, true
	case "clientSetName":
		return s.clientSetName, true
	case "decrBy":
		return s.decrBy, true
	case "geoRadiusStore":
		return s.geoRadiusStore, true
	case "bFExists":
		return s.bFExists, true
	case "tDigestMax":
		return s.tDigestMax, true
	case "commandGetKeysAndFlags":
		return s.commandGetKeysAndFlags, true
	case "geoSearchLocation":
		return s.geoSearchLocation, true
	case "evalShaRO":
		return s.evalShaRO, true
	case "exists":
		return s.exists, true
	case "tDigestInfo":
		return s.tDigestInfo, true
	case "hPExpireWithArgs":
		return s.hPExpireWithArgs, true
	case "clusterAddSlotsRange":
		return s.clusterAddSlotsRange, true
	case "zDiffWithScores":
		return s.zDiffWithScores, true
	case "lPush":
		return s.lPush, true
	case "zRevRangeByScoreWithScores":
		return s.zRevRangeByScoreWithScores, true
	case "geoRadius":
		return s.geoRadius, true
	case "bRPopLPush":
		return s.bRPopLPush, true
	case "jSONArrInsert":
		return s.jSONArrInsert, true
	case "xGroupCreateMkStream":
		return s.xGroupCreateMkStream, true
	case "fTConfigGet":
		return s.fTConfigGet, true
	case "geoDist":
		return s.geoDist, true
	case "xLen":
		return s.xLen, true
	case "rPopCount":
		return s.rPopCount, true
	case "fCall":
		return s.fCall, true
	case "authACL":
		return s.authACL, true
	case "xAutoClaimJustID":
		return s.xAutoClaimJustID, true
	case "zRemRangeByScore":
		return s.zRemRangeByScore, true
	case "hExpireWithArgs":
		return s.hExpireWithArgs, true
	case "jSONObjKeys":
		return s.jSONObjKeys, true
	case "getDel":
		return s.getDel, true
	case "vSimWithArgsWithScores":
		return s.vSimWithArgsWithScores, true
	case "hScan":
		return s.hScan, true
	case "sPop":
		return s.sPop, true
	case "sScan":
		return s.sScan, true
	case "clusterGetKeysInSlot":
		return s.clusterGetKeysInSlot, true
	case "expire":
		return s.expire, true
	case "xAdd":
		return s.xAdd, true
	case "xDel":
		return s.xDel, true
	case "zRevRangeByLex":
		return s.zRevRangeByLex, true
	case "sInter":
		return s.sInter, true
	case "xGroupDestroy":
		return s.xGroupDestroy, true
	case "xGroupSetID":
		return s.xGroupSetID, true
	case "fTConfigSet":
		return s.fTConfigSet, true
	case "strLen":
		return s.strLen, true
	case "renameNX":
		return s.renameNX, true
	case "xRangeN":
		return s.xRangeN, true
	case "xInfoStream":
		return s.xInfoStream, true
	case "bitPosSpan":
		return s.bitPosSpan, true
	case "hSetEX":
		return s.hSetEX, true
	case "zRangeByScoreWithScores":
		return s.zRangeByScoreWithScores, true
	case "get":
		return s.get, true
	case "tSMRevRangeWithArgs":
		return s.tSMRevRangeWithArgs, true
	case "topKCount":
		return s.topKCount, true
	case "xRange":
		return s.xRange, true
	case "lPushX":
		return s.lPushX, true
	case "lCS":
		return s.lCS, true
	case "xAckDel":
		return s.xAckDel, true
	case "zAddGT":
		return s.zAddGT, true
	case "bitOpDiff1":
		return s.bitOpDiff1, true
	case "bFReserveExpansion":
		return s.bFReserveExpansion, true
	case "slaveOf":
		return s.slaveOf, true
	case "bitOpDiff":
		return s.bitOpDiff, true
	case "jSONGetWithArgs":
		return s.jSONGetWithArgs, true
	case "zMPop":
		return s.zMPop, true
	case "bFInfoSize":
		return s.bFInfoSize, true
	case "xGroupDelConsumer":
		return s.xGroupDelConsumer, true
	case "pubSubNumPat":
		return s.pubSubNumPat, true
	case "clientPause":
		return s.clientPause, true
	case "hPExpireAtWithArgs":
		return s.hPExpireAtWithArgs, true
	case "type":
		return s._type, true
	case "incrByFloat":
		return s.incrByFloat, true
	case "hGetAll":
		return s.hGetAll, true
	case "aCLList":
		return s.aCLList, true
	case "zCard":
		return s.zCard, true
	case "xTrimMaxLenApproxMode":
		return s.xTrimMaxLenApproxMode, true
	case "aCLCatArgs":
		return s.aCLCatArgs, true
	case "tSGet":
		return s.tSGet, true
	case "fTExplain":
		return s.fTExplain, true
	case "fTSearchWithArgs":
		return s.fTSearchWithArgs, true
	case "hGetEX":
		return s.hGetEX, true
	case "jSONArrTrim":
		return s.jSONArrTrim, true
	case "swapDB":
		return s.swapDB, true
	case "set":
		return s.set, true
	case "lRem":
		return s.lRem, true
	case "lIndex":
		return s.lIndex, true
	case "hStrLen":
		return s.hStrLen, true
	case "randomKey":
		return s.randomKey, true
	case "bitOpAnd":
		return s.bitOpAnd, true
	case "zRevRange":
		return s.zRevRange, true
	case "bZPopMax":
		return s.bZPopMax, true
	case "zAddArgs":
		return s.zAddArgs, true
	case "zRangeByLex":
		return s.zRangeByLex, true
	case "topKInfo":
		return s.topKInfo, true
	case "hMSet":
		return s.hMSet, true
	case "quit":
		return s.quit, true
	case "clientKillByFilter":
		return s.clientKillByFilter, true
	case "xTrimMaxLenMode":
		return s.xTrimMaxLenMode, true
	case "sDiff":
		return s.sDiff, true
	case "sInterCard":
		return s.sInterCard, true
	case "incrBy":
		return s.incrBy, true
	case "scriptKill":
		return s.scriptKill, true
	case "sortRO":
		return s.sortRO, true
	case "bitOpAndOr":
		return s.bitOpAndOr, true
	case "dBSize":
		return s.dBSize, true
	case "tDigestAdd":
		return s.tDigestAdd, true
	case "tSMRangeWithArgs":
		return s.tSMRangeWithArgs, true
	case "pExpireAt":
		return s.pExpireAt, true
	case "cFReserveMaxIterations":
		return s.cFReserveMaxIterations, true
	case "zIncrBy":
		return s.zIncrBy, true
	case "fTAggregateWithArgs":
		return s.fTAggregateWithArgs, true
	case "tDigestRevRank":
		return s.tDigestRevRank, true
	case "txPipeline":
		return s.txPipeline, true
	case "topKQuery":
		return s.topKQuery, true
	case "clusterKeySlot":
		return s.clusterKeySlot, true
	case "decr":
		return s.decr, true
	case "cMSMerge":
		return s.cMSMerge, true
	case "getSet":
		return s.getSet, true
	case "xTrimMinID":
		return s.xTrimMinID, true
	case "auth":
		return s.auth, true
	case "lSet":
		return s.lSet, true
	case "jSONArrIndex":
		return s.jSONArrIndex, true
	case "clusterInfo":
		return s.clusterInfo, true
	case "eval":
		return s.eval, true
	case "zUnionStore":
		return s.zUnionStore, true
	case "hScanNoValues":
		return s.hScanNoValues, true
	case "vDim":
		return s.vDim, true
	case "zRevRank":
		return s.zRevRank, true
	case "lPop":
		return s.lPop, true
	case "flushAll":
		return s.flushAll, true
	case "evalSha":
		return s.evalSha, true
	case "bLMove":
		return s.bLMove, true
	case "zRevRangeWithScores":
		return s.zRevRangeWithScores, true
	case "sort":
		return s.sort, true
	case "configSet":
		return s.configSet, true
	case "zRevRankWithScore":
		return s.zRevRankWithScore, true
	case "jSONGet":
		return s.jSONGet, true
	case "vEmb":
		return s.vEmb, true
	case "setXX":
		return s.setXX, true
	case "cFInsert":
		return s.cFInsert, true
	case "xTrimMinIDApproxMode":
		return s.xTrimMinIDApproxMode, true
	case "fTSynUpdate":
		return s.fTSynUpdate, true
	case "shutdownSave":
		return s.shutdownSave, true
	case "cMSInitByDim":
		return s.cMSInitByDim, true
	case "fTDictAdd":
		return s.fTDictAdd, true
	case "fT_List":
		return s.fT_List, true
	case "bZPopMin":
		return s.bZPopMin, true
	case "sDiffStore":
		return s.sDiffStore, true
	case "cFExists":
		return s.cFExists, true
	case "vCard":
		return s.vCard, true
	case "bFInsert":
		return s.bFInsert, true
	case "rPopLPush":
		return s.rPopLPush, true
	case "clusterFailover":
		return s.clusterFailover, true
	case "tSCreateRule":
		return s.tSCreateRule, true
	case "commandGetKeys":
		return s.commandGetKeys, true
	case "tDigestCreate":
		return s.tDigestCreate, true
	case "geoRadiusByMember":
		return s.geoRadiusByMember, true
	case "bgSave":
		return s.bgSave, true
	case "jSONStrLen":
		return s.jSONStrLen, true
	case "fTTagVals":
		return s.fTTagVals, true
	case "aCLCat":
		return s.aCLCat, true
	case "cFMExists":
		return s.cFMExists, true
	case "jSONArrAppend":
		return s.jSONArrAppend, true
	case "hTTL":
		return s.hTTL, true
	case "pubSubShardChannels":
		return s.pubSubShardChannels, true
	case "tDigestTrimmedMean":
		return s.tDigestTrimmedMean, true
	case "scriptExists":
		return s.scriptExists, true
	case "bitField":
		return s.bitField, true
	case "objectRefCount":
		return s.objectRefCount, true
	case "clusterSlots":
		return s.clusterSlots, true
	case "clusterDelSlotsRange":
		return s.clusterDelSlotsRange, true
	case "lMPop":
		return s.lMPop, true
	case "bFInfo":
		return s.bFInfo, true
	case "bgRewriteAOF":
		return s.bgRewriteAOF, true
	case "xClaim":
		return s.xClaim, true
	case "hGetDel":
		return s.hGetDel, true
	case "fTSynUpdateWithArgs":
		return s.fTSynUpdateWithArgs, true
	case "lInsert":
		return s.lInsert, true
	case "xRevRange":
		return s.xRevRange, true
	case "fTAliasDel":
		return s.fTAliasDel, true
	case "bFReserve":
		return s.bFReserve, true
	case "tSRevRangeWithArgs":
		return s.tSRevRangeWithArgs, true
	case "jSONObjLen":
		return s.jSONObjLen, true
	case "hPExpireAt":
		return s.hPExpireAt, true
	case "vSimWithScores":
		return s.vSimWithScores, true
	case "slowLogGet":
		return s.slowLogGet, true
	case "del":
		return s.del, true
	case "bFInfoExpansion":
		return s.bFInfoExpansion, true
	case "sIsMember":
		return s.sIsMember, true
	case "objectFreq":
		return s.objectFreq, true
	case "tSInfo":
		return s.tSInfo, true
	case "clusterDelSlots":
		return s.clusterDelSlots, true
	case "hVals":
		return s.hVals, true
	case "cMSQuery":
		return s.cMSQuery, true
	case "unlink":
		return s.unlink, true
	case "tTL":
		return s.tTL, true
	case "aCLSetUser":
		return s.aCLSetUser, true
	case "hLen":
		return s.hLen, true
	case "bRPop":
		return s.bRPop, true
	case "cFInsertNX":
		return s.cFInsertNX, true
	case "cFDel":
		return s.cFDel, true
	case "hExpireAtWithArgs":
		return s.hExpireAtWithArgs, true
	case "sUnion":
		return s.sUnion, true
	case "scanType":
		return s.scanType, true
	case "bitCount":
		return s.bitCount, true
	case "hExpire":
		return s.hExpire, true
	case "bFAdd":
		return s.bFAdd, true
	case "fTSpellCheckWithArgs":
		return s.fTSpellCheckWithArgs, true
	case "hIncrBy":
		return s.hIncrBy, true
	case "topKList":
		return s.topKList, true
	case "xAck":
		return s.xAck, true
	case "lInsertBefore":
		return s.lInsertBefore, true
	case "lPosCount":
		return s.lPosCount, true
	case "zUnionWithScores":
		return s.zUnionWithScores, true
	case "xInfoConsumers":
		return s.xInfoConsumers, true
	case "cFReserveBucketSize":
		return s.cFReserveBucketSize, true
	case "cMSMergeWithWeight":
		return s.cMSMergeWithWeight, true
	case "vRandMember":
		return s.vRandMember, true
	case "jSONMSet":
		return s.jSONMSet, true
	case "clusterMyID":
		return s.clusterMyID, true
	case "xRead":
		return s.xRead, true
	case "setEx":
		return s.setEx, true
	case "rPush":
		return s.rPush, true
	case "cMSInfo":
		return s.cMSInfo, true
	case "tSMGet":
		return s.tSMGet, true
	case "zPopMax":
		return s.zPopMax, true
	case "functionFlushAsync":
		return s.functionFlushAsync, true
	}
	return nil, false
}

func (s *ConnClass) GetMethods() []data.Method {
	return []data.Method{
		s.bRPop,
		s.fTExplainWithArgs,
		s.tSMAdd,
		s.jSONGetWithArgs,
		s.jSONType,
		s.setRange,
		s.clusterFailover,
		s.hSetEXWithArgs,
		s.lCS,
		s.sInterCard,
		s.zMPop,
		s.restoreReplace,
		s.geoRadiusByMemberStore,
		s.fTSearch,
		s.tDigestMax,
		s.sMembers,
		s.zRank,
		s.tDigestCreateWithCompression,
		s.fTSearchWithArgs,
		s.objectEncoding,
		s.objectIdleTime,
		s.zRevRangeByScore,
		s.pubSubShardNumSub,
		s.rPush,
		s.sUnionStore,
		s.zRangeArgsWithScores,
		s.xInfoGroups,
		s.pubSubShardChannels,
		s.vSetAttr,
		s.vLinks,
		s.tSQueryIndex,
		s.xRevRange,
		s.readWrite,
		s.xInfoStreamFull,
		s.vSimWithArgs,
		s.tSIncrByWithArgs,
		s.vAdd,
		s.xPendingExt,
		s.touch,
		s.expireXX,
		s.topKIncrBy,
		s.bitPosSpan,
		s.vClearAttributes,
		s.memoryUsage,
		s.renameNX,
		s.bFInfo,
		s.tDigestTrimmedMean,
		s.rPop,
		s.topKCount,
		s.aCLLogReset,
		s.clusterSlaves,
		s.geoRadiusStore,
		s.jSONForget,
		s.zRemRangeByLex,
		s.zAddArgs,
		s.tSCreateRule,
		s.getRange,
		s.sRandMember,
		s.zRevRangeByLex,
		s.zRangeByScore,
		s.tDigestByRevRank,
		s.hMSet,
		s.tSRangeWithArgs,
		s.fTAliasUpdate,
		s.bitOpAnd,
		s.mSetNX,
		s.xRevRangeN,
		s.lMove,
		s.vLinksWithScores,
		s.xAdd,
		s.xGroupDelConsumer,
		s.rPopLPush,
		s.zInterStore,
		s.hello,
		s.zRangeWithScores,
		s.tSDel,
		s.topKInfo,
		s.expire,
		s.hScanNoValues,
		s.xTrimMaxLenApproxMode,
		s.bFLoadChunk,
		s.jSONMerge,
		s.expireAt,
		s.incrBy,
		s.tSMGet,
		s.zAddXX,
		s.publish,
		s.tSAlter,
		s.zCard,
		s.pFMerge,
		s.tDigestInfo,
		s.geoSearchLocation,
		s.rename,
		s.decrBy,
		s.jSONArrIndexWithArgs,
		s.aCLCatArgs,
		s.functionRestore,
		s.xGroupSetID,
		s.bLPop,
		s.tTL,
		s.bFReserve,
		s.cMSMerge,
		s.fTDictDump,
		s.lRem,
		s.xInfoStream,
		s.aCLDryRun,
		s.hExpire,
		s.clusterInfo,
		s.sInter,
		s.functionList,
		s.jSONObjKeys,
		s.fTDictDel,
		s.getBit,
		s.bitOpNot,
		s.xRead,
		s.lLen,
		s.zInterWithScores,
		s.info,
		s.sortInterfaces,
		s.tDigestCDF,
		s.pubSubChannels,
		s.clusterResetSoft,
		s.clientSetName,
		s.cFInsert,
		s.xAutoClaim,
		s.fTCreate,
		s.functionLoadReplace,
		s.jSONMSetArgs,
		s.slowLogGet,
		s.tDigestRevRank,
		s.bitOpDiff1,
		s.fCallRo,
		s.xReadGroup,
		s.zAdd,
		s.mGet,
		s.cMSMergeWithWeight,
		s.topKReserveWithOptions,
		s.clusterKeySlot,
		s.bLMPop,
		s.flushDBAsync,
		s.pTTL,
		s.xLen,
		s.clusterLinks,
		s.geoSearchStore,
		s.lPush,
		s.configSet,
		s.bRPopLPush,
		s.scanType,
		s.pExpireTime,
		s.cMSInitByProb,
		s.topKAdd,
		s.scriptKill,
		s.lPushX,
		s.sDiff,
		s.readOnly,
		s.fTInfo,
		s.auth,
		s.fTCursorRead,
		s.bFInfoSize,
		s.topKListWithCount,
		s.slaveOf,
		s.zInterCard,
		s.bitFieldRO,
		s.fTConfigSet,
		s.strLen,
		s.fTSpellCheckWithArgs,
		s.cMSIncrBy,
		s.clientID,
		s.clientGetName,
		s.cMSQuery,
		s.migrate,
		s.hTTL,
		s.geoRadiusByMember,
		s.tDigestRank,
		s.xTrimMinIDApprox,
		s.sScan,
		s.zRevRangeWithScores,
		s.clusterSaveConfig,
		s.shutdownNoSave,
		s.infoMap,
		s.tSMRevRangeWithArgs,
		s.jSONArrTrimWithArgs,
		s.tDigestQuantile,
		s.scriptLoad,
		s.clusterCountFailureReports,
		s.hVals,
		s.sMIsMember,
		s.jSONMSet,
		s.clusterMyShardID,
		s.zRangeArgs,
		s.xTrimMinIDMode,
		s.bitOpDiff,
		s.append,
		s.dBSize,
		s.fTExplain,
		s.hSetNX,
		s.close,
		s.zScan,
		s.sCard,
		s.do,
		s.zRange,
		s.clientUnblock,
		s.cFAdd,
		s.zRankWithScore,
		s.rPopCount,
		s.sInterStore,
		s.xRange,
		s.flushDB,
		s.hPExpire,
		s.vRandMember,
		s.bFMExists,
		s.move,
		s.tSRevRange,
		s.time,
		s.sync,
		s.vDim,
		s.zRangeByScoreWithScores,
		s.lInsert,
		s.configGet,
		s.tSRevRangeWithArgs,
		s.quit,
		s.ping,
		s.waitAOF,
		s.sMembersMap,
		s.unlink,
		s.tSMRangeWithArgs,
		s.tSDecrBy,
		s.clientSetInfo,
		s.xInfoConsumers,
		s.sort,
		s.tDigestMin,
		s.bitCount,
		s.jSONObjLen,
		s.lSet,
		s.hSet,
		s.cFScanDump,
		s.xTrimMinIDApproxMode,
		s.evalSha,
		s.lInsertAfter,
		s.fCall,
		s.bFInfoFilters,
		s.fTDictAdd,
		s.vGetAttr,
		s.pipeline,
		s.objectFreq,
		s.hPExpireAtWithArgs,
		s.vCard,
		s.tDigestAdd,
		s.zRandMemberWithScores,
		s.pFCount,
		s.sPublish,
		s.fT_List,
		s.hStrLen,
		s.cMSInitByDim,
		s.cFReserveWithArgs,
		s.incrByFloat,
		s.fTAggregateWithArgs,
		s.vRandMemberCount,
		s.bgSave,
		s.clusterDelSlotsRange,
		s.hScan,
		s.pExpire,
		s.fTTagVals,
		s.hGetEX,
		s.functionStats,
		s.tSMRange,
		s.zUnionWithScores,
		s.vEmb,
		s.authACL,
		s.hExists,
		s.expireNX,
		s.zRevRank,
		s.hGetEXWithArgs,
		s.bFMAdd,
		s.pubSubNumSub,
		s.zRemRangeByScore,
		s.bFExists,
		s.xGroupCreateMkStream,
		s.jSONSetMode,
		s.jSONMGet,
		s.zMScore,
		s.cFExists,
		s.jSONArrInsert,
		s.hIncrByFloat,
		s.jSONArrTrim,
		s.mSet,
		s.commandGetKeys,
		s.fTExplainCli,
		s.pExpireAt,
		s.lPosCount,
		s.rPushX,
		s.getEx,
		s.setEx,
		s.clusterMeet,
		s.hPTTL,
		s.functionDump,
		s.bitOpOr,
		s.vSim,
		s.moduleLoadex,
		s.bFReserveWithArgs,
		s.tSMGetWithArgs,
		s.clusterResetHard,
		s.xDel,
		s.bitField,
		s.tSInfoWithArgs,
		s.zRangeStore,
		s.monitor,
		s.zScore,
		s.functionDelete,
		s.txPipeline,
		s.expireLT,
		s.clientKill,
		s.setXX,
		s.process,
		s.zAddLT,
		s.decr,
		s.expireGT,
		s.tDigestReset,
		s.hKeys,
		s.dump,
		s.flushAll,
		s.fTConfigGet,
		s.xPending,
		s.bZPopMax,
		s.tSGetWithArgs,
		s.jSONNumIncrBy,
		s.zIncrBy,
		s.geoDist,
		s.zRangeByLex,
		s.tDigestCreate,
		s.expireTime,
		s.jSONStrAppend,
		s.fTSynUpdate,
		s.hPExpireAt,
		s.clusterDelSlots,
		s.clientList,
		s.fTSynUpdateWithArgs,
		s.bZMPop,
		s.fTCursorDel,
		s.sIsMember,
		s.exists,
		s.bitPos,
		s.tSRange,
		s.copy,
		s.xTrimMaxLenMode,
		s.cFDel,
		s.clusterAddSlots,
		s.cFReserve,
		s.jSONToggle,
		s.evalRO,
		s.lPos,
		s.sortRO,
		s.bitOpOne,
		s.cFReserveBucketSize,
		s.evalShaRO,
		s.cFInfo,
		s.xTrimMaxLen,
		s.sortStore,
		s.objectRefCount,
		s.sRem,
		s.bgRewriteAOF,
		s.clientInfo,
		s.aCLList,
		s.fTAlter,
		s.aCLDelUser,
		s.clusterGetKeysInSlot,
		s.tSInfo,
		s.bitOpXor,
		s.aCLCat,
		s.string,
		s.swapDB,
		s.functionKill,
		s.txPipelined,
		s.set,
		s.clientUnblockWithError,
		s.tSAdd,
		s.cFMExists,
		s.zDiff,
		s.zDiffWithScores,
		s.setBit,
		s.debugObject,
		s.zRemRangeByRank,
		s.xRangeN,
		s.cFReserveExpansion,
		s.xTrimMinID,
		s.flushAllAsync,
		s.shutdown,
		s.topKReserve,
		s.bFInfoExpansion,
		s.getSet,
		s.fTDropIndexWithArgs,
		s.bFAdd,
		s.bFScanDump,
		s.zRevRankWithScore,
		s.lMPop,
		s.hSetEX,
		s.getDel,
		s.aCLSetUser,
		s.fTAggregate,
		s.zInter,
		s.tSCreateRuleWithArgs,
		s.hGetDel,
		s.fTAliasAdd,
		s.bFInsert,
		s.command,
		s.xGroupDestroy,
		s.setNX,
		s.zAddGT,
		s.lastSave,
		s.sUnion,
		s.clusterSlots,
		s.commandGetKeysAndFlags,
		s.clientUnpause,
		s.jSONGet,
		s.vSimWithArgsWithScores,
		s.xTrimMaxLenApprox,
		s.hDel,
		s.get,
		s.hRandFieldWithValues,
		s.clusterCountKeysInSlot,
		s.lRange,
		s.geoHash,
		s.cFInsertNX,
		s.zLexCount,
		s.hLen,
		s.jSONStrLen,
		s._type,
		s.hExpireAt,
		s.hPExpireTime,
		s.zAddNX,
		s.bFInfoCapacity,
		s.bFReserveNonScaling,
		s.aCLLog,
		s.zPopMin,
		s.bFInfoItems,
		s.clientKillByFilter,
		s.wait,
		s.persist,
		s.functionLoad,
		s.tSDeleteRule,
		s.zPopMax,
		s.xClaimJustID,
		s.lTrim,
		s.hIncrBy,
		s.topKQuery,
		s.functionFlush,
		s.zAddArgsIncr,
		s.save,
		s.scriptExists,
		s.functionFlushAsync,
		s.zRevRange,
		s.clusterShards,
		s.sAdd,
		s.zRandMember,
		s.geoAdd,
		s.pFAdd,
		s.xClaim,
		s.scan,
		s.clusterReplicate,
		s.sPop,
		s.hExpireTime,
		s.tSCreate,
		s.fTSynDump,
		s.lIndex,
		s.clusterForget,
		s.fTDropIndex,
		s.hGetAll,
		s.jSONSet,
		s.tSMRevRange,
		s.geoRadius,
		s.cMSInfo,
		s.xAckDel,
		s.xGroupCreateConsumer,
		s.sPopN,
		s.tSDecrByWithArgs,
		s.fTSpellCheck,
		s.jSONArrPop,
		s.tSGet,
		s.eval,
		s.tSAddWithArgs,
		s.cFReserveMaxIterations,
		s.sRandMemberN,
		s.bitOpAndOr,
		s.xGroupCreate,
		s.cFLoadChunk,
		s._select,
		s.zCount,
		s.sMove,
		s.bFCard,
		s.zDiffStore,
		s.zRem,
		s.keys,
		s.bFReserveExpansion,
		s.jSONDebugMemory,
		s.hGet,
		s.commandList,
		s.pipelined,
		s.hExpireWithArgs,
		s.hPExpireWithArgs,
		s.hMGet,
		s.topKList,
		s.vInfo,
		s.randomKey,
		s.restore,
		s.clusterNodes,
		s.jSONClear,
		s.fTAliasDel,
		s.geoSearch,
		s.jSONDel,
		s.del,
		s.cFAddNX,
		s.jSONArrIndex,
		s.tSCreateWithArgs,
		s.tSIncrBy,
		s.xReadStreams,
		s.vRem,
		s.bLMove,
		s.cFCount,
		s.configResetStat,
		s.geoPos,
		s.jSONArrAppend,
		s.hPersist,
		s.lPop,
		s.jSONArrLen,
		s.xAck,
		s.hExpireAtWithArgs,
		s.zRevRangeByScoreWithScores,
		s.setArgs,
		s.lInsertBefore,
		s.incr,
		s.pubSubNumPat,
		s.tDigestMerge,
		s.bZPopMin,
		s.hRandField,
		s.clusterMyID,
		s.lPopCount,
		s.addHook,
		s.scriptFlush,
		s.xDelEx,
		s.zUnionStore,
		s.sDiffStore,
		s.vAddWithArgs,
		s.tDigestByRank,
		s.xAutoClaimJustID,
		s.bFInfoArg,
		s.vSimWithScores,
		s.clientPause,
		s.echo,
		s.configRewrite,
		s.shutdownSave,
		s.zUnion,
		s.clusterAddSlotsRange,
	}
}

func (s *ConnClass) GetConstruct() data.Method { return nil }

func (s *ConnClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *ConnClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *ConnClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}

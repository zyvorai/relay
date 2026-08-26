// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import React from 'react';
import {Text, View} from 'react-native';
import {useApp} from '../state/AppContext';
import {progressForState} from '../utils/reliability.mjs';
const steps=['Accept','Notify','Ack','Act','Verify'];
export function FlowProgress({state,compact=false}){const {C}=useApp();const p=progressForState(state);return <View style={{flexDirection:'row',alignItems:'center',width:'100%',gap:4}}>{steps.map((s,i)=>{const active=i<p;const current=i===p-1;return <React.Fragment key={s}><View style={{alignItems:'center',minWidth:compact?24:42}}><View style={{width:compact?7:9,height:compact?7:9,borderRadius:10,backgroundColor:active?C.green:C.line,borderWidth:current?3:0,borderColor:current?C.greenSoft:'transparent'}}/>{compact?null:<Text style={{color:active?C.text:C.muted2,fontSize:9,fontWeight:'700',marginTop:5}}>{s}</Text>}</View>{i<steps.length-1?<View style={{flex:1,height:2,backgroundColor:i<p-1?C.green:C.line}}/>:null}</React.Fragment>})}</View>}

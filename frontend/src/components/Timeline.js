// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import React from 'react';
import {Text, View} from 'react-native';
import {useApp} from '../state/AppContext';
import {Badge} from './UI';
export function Timeline({items=[]}){const {C}=useApp();return <View>{items.map((x,i)=><View key={`${x.seq||i}-${x.at}`} style={{flexDirection:'row',gap:12,minHeight:66}}><View style={{alignItems:'center',width:18}}><View style={{width:9,height:9,borderRadius:9,backgroundColor:i===items.length-1?C.green:C.muted2,marginTop:5}}/>{i<items.length-1?<View style={{width:1,flex:1,backgroundColor:C.line,marginVertical:5}}/>:null}</View><View style={{flex:1,paddingBottom:14}}><View style={{flexDirection:'row',justifyContent:'space-between',gap:8}}><Text style={{color:C.text,fontWeight:'800',fontSize:13}}>{x.message||x.kind}</Text><Text style={{color:C.muted2,fontSize:10}}>{new Date(x.at).toLocaleTimeString([], {hour:'2-digit',minute:'2-digit',second:'2-digit'})}</Text></View><View style={{flexDirection:'row',alignItems:'center',gap:8,marginTop:6}}><Badge state={x.state}/>{x.actor?<Text style={{color:C.muted,fontSize:11}}>by {x.actor}</Text>:null}</View></View></View>)}</View>}

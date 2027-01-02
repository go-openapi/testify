---
title: "Quick API index"
description: |
  API Quick Index & Metrics.
weight: -1
---

## Domains

All assertions are classified into **20** domains to help navigate the API, depending on your use case.

## API metrics

Counts for core functionality, and generated variants (formatted, forward, forward-formatted).

Counted for a go1.27 build. Generic assertions gain their forward and forward-formatted variants
(the methods of the `Assertions` type) from go1.27 on, the first release that accepts type parameters
on methods; on go1.26 those two variants per generic assertion are excluded by their `//go:build` guard.

| Kind                      | Count             | Note |
| ------------------------- | ----------------- | ---- |
| All core functions             | 159 | Maintained core (internal) |
| All core assertions       | 148 | Usage with `*testing.T` (per package) |
| Generic assertions        | 57   | Type-safe assertions ("T" suffix) (per package) |
| Helpers (not assertions)  | 11    | General-purpose utilities, not assertions (per package) |
| Others                    | 0     | |
| assert/require variants   | 592 | Generated variants |
| Total assertions variants | 1184 | Available assertions API |
| Constructors              | 2                     | Builders of Assertion values |
| Total API surface         | 1208 | All variants, constructors and helpers over all packages |

## Quick index

Table of core assertions, excluding variants. Each function is side by side with its logical opposite (when available).

| Assertion                | Opposite          | Domain | Kind |
| ------------------------ | ----------------- | ------ | ---- |
| [Blocked](condition/#blocked) | [NotBlocked](condition/#notblocked) | condition |  |
| [BlockedT[E any, CHAN ~chan E]](condition/#blockedte-any-chan-chan-e) {{% icon icon="star" color=orange %}} | [NotBlockedT](condition/#notblockedte-any-chan-chan-e) | condition |  |
| [CallerInfo](common/#callerinfo) |  | common | helper |
| [Condition](condition/#condition) |  | condition |  |
| [Consistently[C Conditioner]](async/#consistentlyc-conditioner) {{% icon icon="star" color=orange %}} |  | async |  |
| [Contains](collection/#contains) | [NotContains](collection/#notcontains) | collection |  |
| [DirExists](file/#direxists) | [DirNotExists](file/#dirnotexists) | file |  |
| [ElementsMatch](collection/#elementsmatch) | [NotElementsMatch](collection/#notelementsmatch) | collection |  |
| [ElementsMatchT[E comparable]](collection/#elementsmatchte-comparable) {{% icon icon="star" color=orange %}} | [NotElementsMatchT](collection/#notelementsmatchte-comparable) | collection |  |
| [Empty](equality/#empty) | [NotEmpty](equality/#notempty) | equality |  |
| [Equal](equality/#equal) | [NotEqual](equality/#notequal) | equality |  |
| [EqualError](error/#equalerror) |  | error |  |
| [EqualExportedValues](equality/#equalexportedvalues) |  | equality |  |
| [EqualT[V comparable]](equality/#equaltv-comparable) {{% icon icon="star" color=orange %}} | [NotEqualT](equality/#notequaltv-comparable) | equality |  |
| [EqualValues](equality/#equalvalues) | [NotEqualValues](equality/#notequalvalues) | equality |  |
| [Error](error/#error) | [NoError](error/#noerror) | error |  |
| [ErrorAs](error/#erroras) | [NotErrorAs](error/#noterroras) | error |  |
| [ErrorAsType[E error]](error/#errorastypee-error) {{% icon icon="star" color=orange %}} | [NotErrorAsType](error/#noterrorastypee-error) | error |  |
| [ErrorContains](error/#errorcontains) | [ErrorNotContains](error/#errornotcontains) | error |  |
| [ErrorIs](error/#erroris) | [NotErrorIs](error/#noterroris) | error |  |
| [EventuallyWith[C CollectibleConditioner]](async/#eventuallywithc-collectibleconditioner) {{% icon icon="star" color=orange %}} |  | async |  |
| [Eventually[C Conditioner]](async/#eventuallyc-conditioner) {{% icon icon="star" color=orange %}} | [Never](async/#neverc-neverconditioner) | async |  |
| [Exactly](equality/#exactly) |  | equality |  |
| [Fail](testing/#fail) |  | testing |  |
| [FailNow](testing/#failnow) |  | testing |  |
| [FileEmpty](file/#fileempty) | [FileNotEmpty](file/#filenotempty) | file |  |
| [FileExists](file/#fileexists) | [FileNotExists](file/#filenotexists) | file |  |
| [Greater](comparison/#greater) | [LessOrEqual](comparison/#lessorequal) | comparison |  |
| [GreaterOrEqual](comparison/#greaterorequal) | [Less](comparison/#less) | comparison |  |
| [GreaterOrEqualT[Orderable Ordered]](comparison/#greaterorequaltorderable-ordered) {{% icon icon="star" color=orange %}} | [LessT](comparison/#lesstorderable-ordered) | comparison |  |
| [GreaterT[Orderable Ordered]](comparison/#greatertorderable-ordered) {{% icon icon="star" color=orange %}} | [LessOrEqualT](comparison/#lessorequaltorderable-ordered) | comparison |  |
| [HTTPBody](http/#httpbody) |  | http | helper |
| [HTTPBodyContains](http/#httpbodycontains) | [HTTPBodyNotContains](http/#httpbodynotcontains) | http |  |
| [HTTPError](http/#httperror) |  | http |  |
| [HTTPRedirect](http/#httpredirect) |  | http |  |
| [HTTPStatusCode](http/#httpstatuscode) |  | http |  |
| [HTTPSuccess](http/#httpsuccess) |  | http |  |
| [Implements](type/#implements) | [NotImplements](type/#notimplements) | type |  |
| [InDelta](number/#indelta) |  | number |  |
| [InDeltaMapValues](number/#indeltamapvalues) |  | number |  |
| [InDeltaSlice](number/#indeltaslice) |  | number |  |
| [InDeltaT[Number Measurable]](number/#indeltatnumber-measurable) {{% icon icon="star" color=orange %}} |  | number |  |
| [InEpsilon](number/#inepsilon) |  | number |  |
| [InEpsilonSlice](number/#inepsilonslice) |  | number |  |
| [InEpsilonSymmetric](number/#inepsilonsymmetric) |  | number |  |
| [InEpsilonSymmetricT[Number Measurable]](number/#inepsilonsymmetrictnumber-measurable) {{% icon icon="star" color=orange %}} |  | number |  |
| [InEpsilonT[Number Measurable]](number/#inepsilontnumber-measurable) {{% icon icon="star" color=orange %}} |  | number |  |
| [IsDecreasing](ordering/#isdecreasing) | [IsNonDecreasing](ordering/#isnondecreasing) | ordering |  |
| [IsDecreasingT[OrderedSlice ~[]E, E Ordered]](ordering/#isdecreasingtorderedslice-e-e-ordered) {{% icon icon="star" color=orange %}} | [IsNonDecreasingT](ordering/#isnondecreasingtorderedslice-e-e-ordered) | ordering |  |
| [IsIncreasing](ordering/#isincreasing) | [IsNonIncreasing](ordering/#isnonincreasing) | ordering |  |
| [IsIncreasingT[OrderedSlice ~[]E, E Ordered]](ordering/#isincreasingtorderedslice-e-e-ordered) {{% icon icon="star" color=orange %}} | [IsNonIncreasingT](ordering/#isnonincreasingtorderedslice-e-e-ordered) | ordering |  |
| [IsOfTypeT[EType any]](type/#isoftypetetype-any) {{% icon icon="star" color=orange %}} | [IsNotOfTypeT](type/#isnotoftypetetype-any) | type |  |
| [IsType](type/#istype) | [IsNotType](type/#isnottype) | type |  |
| [JSONEq](json/#jsoneq) |  | json |  |
| [JSONEqBytes](json/#jsoneqbytes) |  | json |  |
| [JSONEqOrdered](json/#jsoneqordered) |  | json |  |
| [JSONEqOrderedBytes](json/#jsoneqorderedbytes) |  | json |  |
| [JSONEqOrderedT[EDoc, ADoc RText]](json/#jsoneqorderedtedoc-adoc-rtext) {{% icon icon="star" color=orange %}} |  | json |  |
| [JSONEqT[EDoc, ADoc RText]](json/#jsoneqtedoc-adoc-rtext) {{% icon icon="star" color=orange %}} |  | json |  |
| [JSONMarshalAsT[EDoc RText]](json/#jsonmarshalastedoc-rtext) {{% icon icon="star" color=orange %}} |  | json |  |
| [JSONUnmarshalAsT[Object any, ADoc RText]](json/#jsonunmarshalastobject-any-adoc-rtext) {{% icon icon="star" color=orange %}} |  | json |  |
| [Kind](type/#kind) | [NotKind](type/#notkind) | type |  |
| [Len](collection/#len) |  | collection |  |
| [MapContainsT[Map ~map[K]V, K comparable, V any]](collection/#mapcontainstmap-mapkv-k-comparable-v-any) {{% icon icon="star" color=orange %}} | [MapNotContainsT](collection/#mapnotcontainstmap-mapkv-k-comparable-v-any) | collection |  |
| [MapEqualT[K, V comparable]](collection/#mapequaltk-v-comparable) {{% icon icon="star" color=orange %}} | [MapNotEqualT](collection/#mapnotequaltk-v-comparable) | collection |  |
| [Nil](equality/#nil) | [NotNil](equality/#notnil) | equality |  |
| [NoFileDescriptorLeak](safety/#nofiledescriptorleak) |  | safety |  |
| [NoGoRoutineLeak](safety/#nogoroutineleak) |  | safety |  |
| [ObjectsAreEqual](common/#objectsareequal) |  | common | helper |
| [ObjectsAreEqualValues](common/#objectsareequalvalues) |  | common | helper |
| [Panics](panic/#panics) | [NotPanics](panic/#notpanics) | panic |  |
| [PanicsWithError](panic/#panicswitherror) |  | panic |  |
| [PanicsWithErrorIs](panic/#panicswitherroris) |  | panic |  |
| [PanicsWithValue](panic/#panicswithvalue) |  | panic |  |
| [Positive](comparison/#positive) | [Negative](comparison/#negative) | comparison |  |
| [PositiveT[SignedNumber SignedNumeric]](comparison/#positivetsignednumber-signednumeric) {{% icon icon="star" color=orange %}} | [NegativeT](comparison/#negativetsignednumber-signednumeric) | comparison |  |
| [Regexp](string/#regexp) | [NotRegexp](string/#notregexp) | string |  |
| [RegexpT[Rex RegExp, ADoc Text]](string/#regexptrex-regexp-adoc-text) {{% icon icon="star" color=orange %}} | [NotRegexpT](string/#notregexptrex-regexp-adoc-text) | string |  |
| [Same](equality/#same) | [NotSame](equality/#notsame) | equality |  |
| [SameT[P any]](equality/#sametp-any) {{% icon icon="star" color=orange %}} | [NotSameT](equality/#notsametp-any) | equality |  |
| [SeqContainsT[E comparable]](collection/#seqcontainste-comparable) {{% icon icon="star" color=orange %}} | [SeqNotContainsT](collection/#seqnotcontainste-comparable) | collection |  |
| [SliceContainsT[Slice ~[]E, E comparable]](collection/#slicecontainstslice-e-e-comparable) {{% icon icon="star" color=orange %}} | [SliceNotContainsT](collection/#slicenotcontainstslice-e-e-comparable) | collection |  |
| [SliceEqualT[E comparable]](collection/#sliceequalte-comparable) {{% icon icon="star" color=orange %}} | [SliceNotEqualT](collection/#slicenotequalte-comparable) | collection |  |
| [SliceSubsetT[Slice ~[]E, E comparable]](collection/#slicesubsettslice-e-e-comparable) {{% icon icon="star" color=orange %}} | [SliceNotSubsetT](collection/#slicenotsubsettslice-e-e-comparable) | collection |  |
| [SortedT[OrderedSlice ~[]E, E Ordered]](ordering/#sortedtorderedslice-e-e-ordered) {{% icon icon="star" color=orange %}} | [NotSortedT](ordering/#notsortedtorderedslice-e-e-ordered) | ordering |  |
| [StringContainsT[ADoc, EDoc Text]](collection/#stringcontainstadoc-edoc-text) {{% icon icon="star" color=orange %}} | [StringNotContainsT](collection/#stringnotcontainstadoc-edoc-text) | collection |  |
| [Subset](collection/#subset) | [NotSubset](collection/#notsubset) | collection |  |
| [True](boolean/#true) | [False](boolean/#false) | boolean |  |
| [TrueT[B Boolean]](boolean/#truetb-boolean) {{% icon icon="star" color=orange %}} | [FalseT](boolean/#falsetb-boolean) | boolean |  |
| [URLEq](http/#urleq) |  | http |  |
| [WithHunkSize](common/#withhunksize) |  | common | helper |
| [WithJSONDuplicateKeys](common/#withjsonduplicatekeys) |  | common | helper |
| [WithJSONNumber](common/#withjsonnumber) |  | common | helper |
| [WithStringer](common/#withstringer) |  | common | helper |
| [WithYAML11](common/#withyaml11) |  | common | helper |
| [WithYAMLDuplicateKeys](common/#withyamlduplicatekeys) |  | common | helper |
| [WithYAMLMergeKeys](common/#withyamlmergekeys) |  | common | helper |
| [WithinDuration](time/#withinduration) |  | time |  |
| [WithinRange](time/#withinrange) |  | time |  |
| [YAMLEq](yaml/#yamleq) |  | yaml |  |
| [YAMLEqBytes](yaml/#yamleqbytes) |  | yaml |  |
| [YAMLEqOrdered](yaml/#yamleqordered) |  | yaml |  |
| [YAMLEqOrderedBytes](yaml/#yamleqorderedbytes) |  | yaml |  |
| [YAMLEqOrderedT[EDoc, ADoc RText]](yaml/#yamleqorderedtedoc-adoc-rtext) {{% icon icon="star" color=orange %}} |  | yaml |  |
| [YAMLEqT[EDoc, ADoc RText]](yaml/#yamleqtedoc-adoc-rtext) {{% icon icon="star" color=orange %}} |  | yaml |  |
| [YAMLMarshalAsT[EDoc RText]](yaml/#yamlmarshalastedoc-rtext) {{% icon icon="star" color=orange %}} |  | yaml |  |
| [YAMLUnmarshalAsT[Object any, ADoc RText]](yaml/#yamlunmarshalastobject-any-adoc-rtext) {{% icon icon="star" color=orange %}} |  | yaml |  |
| [Zero](type/#zero) | [NotZero](type/#notzero) | type |  |


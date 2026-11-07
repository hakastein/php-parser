// line internal/php8/scanner.rl:1
package php8

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/VKCOM/php-parser/pkg/token"
)

// line internal/php8/scanner.go:13
const lexer_start int = 157
const lexer_first_final int = 157
const lexer_error int = 0

const lexer_en_main int = 157
const lexer_en_html int = 160
const lexer_en_php int = 167
const lexer_en_property int = 540
const lexer_en_nowdoc int = 547
const lexer_en_heredoc int = 551
const lexer_en_backqote int = 558
const lexer_en_template_string int = 564
const lexer_en_heredoc_end int = 570
const lexer_en_string_var int = 572
const lexer_en_string_var_index int = 578
const lexer_en_string_var_name int = 589
const lexer_en_halt_compiller_open_parenthesis int = 591
const lexer_en_halt_compiller_close_parenthesis int = 595
const lexer_en_halt_compiller_close_semicolon int = 599
const lexer_en_halt_compiller_end int = 603

// line internal/php8/scanner.rl:17

func initLexer(lex *Lexer) {

	// line internal/php8/scanner.go:39
	{
		lex.cs = lexer_start
		lex.top = 0
		lex.ts = 0
		lex.te = 0
		lex.act = 0
	}

	// line internal/php8/scanner.rl:21
}

func (lex *Lexer) Lex() *token.Token {
	eof := lex.pe
	var tok token.ID

	tkn := lex.tokenPool.Get()

	lblStart := 0
	lblEnd := 0

	_, _ = lblStart, lblEnd

	// line internal/php8/scanner.go:61
	{
		var _widec int16
		if (lex.p) == (lex.pe) {
			goto _test_eof
		}
		goto _resume

	_again:
		switch lex.cs {
		case 157:
			goto st157
		case 158:
			goto st158
		case 1:
			goto st1
		case 159:
			goto st159
		case 160:
			goto st160
		case 161:
			goto st161
		case 162:
			goto st162
		case 163:
			goto st163
		case 164:
			goto st164
		case 165:
			goto st165
		case 2:
			goto st2
		case 3:
			goto st3
		case 4:
			goto st4
		case 166:
			goto st166
		case 5:
			goto st5
		case 167:
			goto st167
		case 168:
			goto st168
		case 169:
			goto st169
		case 6:
			goto st6
		case 170:
			goto st170
		case 171:
			goto st171
		case 172:
			goto st172
		case 173:
			goto st173
		case 7:
			goto st7
		case 8:
			goto st8
		case 9:
			goto st9
		case 10:
			goto st10
		case 174:
			goto st174
		case 175:
			goto st175
		case 176:
			goto st176
		case 177:
			goto st177
		case 178:
			goto st178
		case 179:
			goto st179
		case 180:
			goto st180
		case 181:
			goto st181
		case 182:
			goto st182
		case 183:
			goto st183
		case 184:
			goto st184
		case 185:
			goto st185
		case 11:
			goto st11
		case 186:
			goto st186
		case 12:
			goto st12
		case 187:
			goto st187
		case 13:
			goto st13
		case 14:
			goto st14
		case 188:
			goto st188
		case 15:
			goto st15
		case 16:
			goto st16
		case 17:
			goto st17
		case 18:
			goto st18
		case 19:
			goto st19
		case 20:
			goto st20
		case 21:
			goto st21
		case 22:
			goto st22
		case 23:
			goto st23
		case 24:
			goto st24
		case 25:
			goto st25
		case 26:
			goto st26
		case 27:
			goto st27
		case 28:
			goto st28
		case 29:
			goto st29
		case 30:
			goto st30
		case 31:
			goto st31
		case 32:
			goto st32
		case 33:
			goto st33
		case 34:
			goto st34
		case 35:
			goto st35
		case 36:
			goto st36
		case 37:
			goto st37
		case 38:
			goto st38
		case 39:
			goto st39
		case 40:
			goto st40
		case 41:
			goto st41
		case 42:
			goto st42
		case 43:
			goto st43
		case 44:
			goto st44
		case 45:
			goto st45
		case 46:
			goto st46
		case 47:
			goto st47
		case 48:
			goto st48
		case 49:
			goto st49
		case 50:
			goto st50
		case 51:
			goto st51
		case 52:
			goto st52
		case 53:
			goto st53
		case 54:
			goto st54
		case 55:
			goto st55
		case 56:
			goto st56
		case 57:
			goto st57
		case 58:
			goto st58
		case 59:
			goto st59
		case 60:
			goto st60
		case 61:
			goto st61
		case 62:
			goto st62
		case 63:
			goto st63
		case 64:
			goto st64
		case 65:
			goto st65
		case 66:
			goto st66
		case 67:
			goto st67
		case 68:
			goto st68
		case 69:
			goto st69
		case 189:
			goto st189
		case 190:
			goto st190
		case 191:
			goto st191
		case 192:
			goto st192
		case 193:
			goto st193
		case 70:
			goto st70
		case 194:
			goto st194
		case 71:
			goto st71
		case 72:
			goto st72
		case 195:
			goto st195
		case 73:
			goto st73
		case 196:
			goto st196
		case 74:
			goto st74
		case 75:
			goto st75
		case 76:
			goto st76
		case 197:
			goto st197
		case 198:
			goto st198
		case 199:
			goto st199
		case 77:
			goto st77
		case 78:
			goto st78
		case 200:
			goto st200
		case 79:
			goto st79
		case 201:
			goto st201
		case 80:
			goto st80
		case 202:
			goto st202
		case 203:
			goto st203
		case 204:
			goto st204
		case 81:
			goto st81
		case 82:
			goto st82
		case 83:
			goto st83
		case 84:
			goto st84
		case 205:
			goto st205
		case 206:
			goto st206
		case 85:
			goto st85
		case 207:
			goto st207
		case 208:
			goto st208
		case 86:
			goto st86
		case 87:
			goto st87
		case 88:
			goto st88
		case 89:
			goto st89
		case 209:
			goto st209
		case 90:
			goto st90
		case 91:
			goto st91
		case 92:
			goto st92
		case 93:
			goto st93
		case 210:
			goto st210
		case 211:
			goto st211
		case 212:
			goto st212
		case 213:
			goto st213
		case 214:
			goto st214
		case 215:
			goto st215
		case 94:
			goto st94
		case 216:
			goto st216
		case 217:
			goto st217
		case 95:
			goto st95
		case 218:
			goto st218
		case 219:
			goto st219
		case 220:
			goto st220
		case 96:
			goto st96
		case 221:
			goto st221
		case 222:
			goto st222
		case 223:
			goto st223
		case 224:
			goto st224
		case 225:
			goto st225
		case 226:
			goto st226
		case 227:
			goto st227
		case 228:
			goto st228
		case 229:
			goto st229
		case 230:
			goto st230
		case 231:
			goto st231
		case 232:
			goto st232
		case 97:
			goto st97
		case 98:
			goto st98
		case 233:
			goto st233
		case 234:
			goto st234
		case 235:
			goto st235
		case 236:
			goto st236
		case 237:
			goto st237
		case 238:
			goto st238
		case 239:
			goto st239
		case 240:
			goto st240
		case 241:
			goto st241
		case 242:
			goto st242
		case 243:
			goto st243
		case 244:
			goto st244
		case 245:
			goto st245
		case 246:
			goto st246
		case 247:
			goto st247
		case 248:
			goto st248
		case 249:
			goto st249
		case 250:
			goto st250
		case 251:
			goto st251
		case 252:
			goto st252
		case 253:
			goto st253
		case 254:
			goto st254
		case 255:
			goto st255
		case 256:
			goto st256
		case 257:
			goto st257
		case 258:
			goto st258
		case 259:
			goto st259
		case 260:
			goto st260
		case 261:
			goto st261
		case 262:
			goto st262
		case 263:
			goto st263
		case 264:
			goto st264
		case 265:
			goto st265
		case 266:
			goto st266
		case 267:
			goto st267
		case 268:
			goto st268
		case 269:
			goto st269
		case 270:
			goto st270
		case 271:
			goto st271
		case 272:
			goto st272
		case 273:
			goto st273
		case 274:
			goto st274
		case 275:
			goto st275
		case 276:
			goto st276
		case 277:
			goto st277
		case 278:
			goto st278
		case 279:
			goto st279
		case 280:
			goto st280
		case 281:
			goto st281
		case 282:
			goto st282
		case 283:
			goto st283
		case 284:
			goto st284
		case 285:
			goto st285
		case 286:
			goto st286
		case 287:
			goto st287
		case 288:
			goto st288
		case 289:
			goto st289
		case 290:
			goto st290
		case 291:
			goto st291
		case 292:
			goto st292
		case 293:
			goto st293
		case 294:
			goto st294
		case 295:
			goto st295
		case 296:
			goto st296
		case 297:
			goto st297
		case 298:
			goto st298
		case 299:
			goto st299
		case 300:
			goto st300
		case 301:
			goto st301
		case 302:
			goto st302
		case 303:
			goto st303
		case 304:
			goto st304
		case 305:
			goto st305
		case 306:
			goto st306
		case 307:
			goto st307
		case 308:
			goto st308
		case 309:
			goto st309
		case 310:
			goto st310
		case 311:
			goto st311
		case 99:
			goto st99
		case 100:
			goto st100
		case 101:
			goto st101
		case 102:
			goto st102
		case 103:
			goto st103
		case 104:
			goto st104
		case 105:
			goto st105
		case 106:
			goto st106
		case 312:
			goto st312
		case 107:
			goto st107
		case 108:
			goto st108
		case 109:
			goto st109
		case 110:
			goto st110
		case 111:
			goto st111
		case 313:
			goto st313
		case 112:
			goto st112
		case 113:
			goto st113
		case 114:
			goto st114
		case 115:
			goto st115
		case 116:
			goto st116
		case 117:
			goto st117
		case 118:
			goto st118
		case 314:
			goto st314
		case 315:
			goto st315
		case 316:
			goto st316
		case 317:
			goto st317
		case 318:
			goto st318
		case 319:
			goto st319
		case 320:
			goto st320
		case 321:
			goto st321
		case 322:
			goto st322
		case 323:
			goto st323
		case 324:
			goto st324
		case 325:
			goto st325
		case 326:
			goto st326
		case 327:
			goto st327
		case 328:
			goto st328
		case 329:
			goto st329
		case 330:
			goto st330
		case 331:
			goto st331
		case 332:
			goto st332
		case 333:
			goto st333
		case 334:
			goto st334
		case 335:
			goto st335
		case 336:
			goto st336
		case 337:
			goto st337
		case 338:
			goto st338
		case 339:
			goto st339
		case 340:
			goto st340
		case 341:
			goto st341
		case 342:
			goto st342
		case 343:
			goto st343
		case 344:
			goto st344
		case 345:
			goto st345
		case 346:
			goto st346
		case 347:
			goto st347
		case 348:
			goto st348
		case 349:
			goto st349
		case 350:
			goto st350
		case 351:
			goto st351
		case 352:
			goto st352
		case 353:
			goto st353
		case 354:
			goto st354
		case 355:
			goto st355
		case 356:
			goto st356
		case 357:
			goto st357
		case 358:
			goto st358
		case 359:
			goto st359
		case 360:
			goto st360
		case 361:
			goto st361
		case 362:
			goto st362
		case 363:
			goto st363
		case 364:
			goto st364
		case 365:
			goto st365
		case 366:
			goto st366
		case 367:
			goto st367
		case 368:
			goto st368
		case 369:
			goto st369
		case 370:
			goto st370
		case 371:
			goto st371
		case 372:
			goto st372
		case 373:
			goto st373
		case 374:
			goto st374
		case 375:
			goto st375
		case 376:
			goto st376
		case 377:
			goto st377
		case 378:
			goto st378
		case 379:
			goto st379
		case 380:
			goto st380
		case 381:
			goto st381
		case 382:
			goto st382
		case 383:
			goto st383
		case 384:
			goto st384
		case 385:
			goto st385
		case 386:
			goto st386
		case 387:
			goto st387
		case 388:
			goto st388
		case 389:
			goto st389
		case 390:
			goto st390
		case 391:
			goto st391
		case 392:
			goto st392
		case 393:
			goto st393
		case 394:
			goto st394
		case 119:
			goto st119
		case 395:
			goto st395
		case 396:
			goto st396
		case 397:
			goto st397
		case 398:
			goto st398
		case 399:
			goto st399
		case 400:
			goto st400
		case 401:
			goto st401
		case 402:
			goto st402
		case 403:
			goto st403
		case 404:
			goto st404
		case 405:
			goto st405
		case 120:
			goto st120
		case 121:
			goto st121
		case 122:
			goto st122
		case 123:
			goto st123
		case 406:
			goto st406
		case 407:
			goto st407
		case 408:
			goto st408
		case 409:
			goto st409
		case 410:
			goto st410
		case 411:
			goto st411
		case 412:
			goto st412
		case 124:
			goto st124
		case 125:
			goto st125
		case 126:
			goto st126
		case 127:
			goto st127
		case 413:
			goto st413
		case 414:
			goto st414
		case 415:
			goto st415
		case 416:
			goto st416
		case 417:
			goto st417
		case 128:
			goto st128
		case 129:
			goto st129
		case 130:
			goto st130
		case 131:
			goto st131
		case 418:
			goto st418
		case 419:
			goto st419
		case 420:
			goto st420
		case 421:
			goto st421
		case 422:
			goto st422
		case 423:
			goto st423
		case 424:
			goto st424
		case 425:
			goto st425
		case 426:
			goto st426
		case 427:
			goto st427
		case 428:
			goto st428
		case 429:
			goto st429
		case 430:
			goto st430
		case 431:
			goto st431
		case 432:
			goto st432
		case 433:
			goto st433
		case 434:
			goto st434
		case 435:
			goto st435
		case 436:
			goto st436
		case 437:
			goto st437
		case 438:
			goto st438
		case 439:
			goto st439
		case 440:
			goto st440
		case 441:
			goto st441
		case 442:
			goto st442
		case 443:
			goto st443
		case 444:
			goto st444
		case 445:
			goto st445
		case 446:
			goto st446
		case 447:
			goto st447
		case 448:
			goto st448
		case 449:
			goto st449
		case 450:
			goto st450
		case 451:
			goto st451
		case 452:
			goto st452
		case 453:
			goto st453
		case 454:
			goto st454
		case 455:
			goto st455
		case 456:
			goto st456
		case 457:
			goto st457
		case 458:
			goto st458
		case 459:
			goto st459
		case 460:
			goto st460
		case 461:
			goto st461
		case 462:
			goto st462
		case 463:
			goto st463
		case 464:
			goto st464
		case 465:
			goto st465
		case 466:
			goto st466
		case 467:
			goto st467
		case 468:
			goto st468
		case 469:
			goto st469
		case 470:
			goto st470
		case 132:
			goto st132
		case 133:
			goto st133
		case 134:
			goto st134
		case 135:
			goto st135
		case 136:
			goto st136
		case 137:
			goto st137
		case 471:
			goto st471
		case 472:
			goto st472
		case 138:
			goto st138
		case 473:
			goto st473
		case 474:
			goto st474
		case 475:
			goto st475
		case 476:
			goto st476
		case 477:
			goto st477
		case 478:
			goto st478
		case 479:
			goto st479
		case 480:
			goto st480
		case 481:
			goto st481
		case 482:
			goto st482
		case 483:
			goto st483
		case 484:
			goto st484
		case 485:
			goto st485
		case 486:
			goto st486
		case 487:
			goto st487
		case 488:
			goto st488
		case 489:
			goto st489
		case 490:
			goto st490
		case 491:
			goto st491
		case 492:
			goto st492
		case 493:
			goto st493
		case 494:
			goto st494
		case 495:
			goto st495
		case 496:
			goto st496
		case 497:
			goto st497
		case 498:
			goto st498
		case 499:
			goto st499
		case 500:
			goto st500
		case 501:
			goto st501
		case 502:
			goto st502
		case 503:
			goto st503
		case 504:
			goto st504
		case 505:
			goto st505
		case 506:
			goto st506
		case 507:
			goto st507
		case 508:
			goto st508
		case 509:
			goto st509
		case 510:
			goto st510
		case 511:
			goto st511
		case 512:
			goto st512
		case 513:
			goto st513
		case 514:
			goto st514
		case 515:
			goto st515
		case 516:
			goto st516
		case 517:
			goto st517
		case 518:
			goto st518
		case 519:
			goto st519
		case 520:
			goto st520
		case 521:
			goto st521
		case 522:
			goto st522
		case 523:
			goto st523
		case 524:
			goto st524
		case 525:
			goto st525
		case 526:
			goto st526
		case 527:
			goto st527
		case 528:
			goto st528
		case 529:
			goto st529
		case 530:
			goto st530
		case 531:
			goto st531
		case 532:
			goto st532
		case 533:
			goto st533
		case 534:
			goto st534
		case 535:
			goto st535
		case 536:
			goto st536
		case 537:
			goto st537
		case 538:
			goto st538
		case 539:
			goto st539
		case 540:
			goto st540
		case 541:
			goto st541
		case 542:
			goto st542
		case 139:
			goto st139
		case 543:
			goto st543
		case 544:
			goto st544
		case 545:
			goto st545
		case 140:
			goto st140
		case 546:
			goto st546
		case 547:
			goto st547
		case 0:
			goto st0
		case 548:
			goto st548
		case 549:
			goto st549
		case 550:
			goto st550
		case 551:
			goto st551
		case 552:
			goto st552
		case 141:
			goto st141
		case 553:
			goto st553
		case 554:
			goto st554
		case 555:
			goto st555
		case 556:
			goto st556
		case 557:
			goto st557
		case 558:
			goto st558
		case 142:
			goto st142
		case 143:
			goto st143
		case 559:
			goto st559
		case 560:
			goto st560
		case 561:
			goto st561
		case 562:
			goto st562
		case 563:
			goto st563
		case 564:
			goto st564
		case 144:
			goto st144
		case 145:
			goto st145
		case 565:
			goto st565
		case 566:
			goto st566
		case 567:
			goto st567
		case 568:
			goto st568
		case 569:
			goto st569
		case 570:
			goto st570
		case 571:
			goto st571
		case 572:
			goto st572
		case 573:
			goto st573
		case 574:
			goto st574
		case 575:
			goto st575
		case 146:
			goto st146
		case 576:
			goto st576
		case 147:
			goto st147
		case 148:
			goto st148
		case 577:
			goto st577
		case 578:
			goto st578
		case 579:
			goto st579
		case 580:
			goto st580
		case 581:
			goto st581
		case 582:
			goto st582
		case 583:
			goto st583
		case 584:
			goto st584
		case 149:
			goto st149
		case 150:
			goto st150
		case 585:
			goto st585
		case 151:
			goto st151
		case 586:
			goto st586
		case 152:
			goto st152
		case 587:
			goto st587
		case 588:
			goto st588
		case 589:
			goto st589
		case 590:
			goto st590
		case 153:
			goto st153
		case 591:
			goto st591
		case 592:
			goto st592
		case 593:
			goto st593
		case 154:
			goto st154
		case 594:
			goto st594
		case 595:
			goto st595
		case 596:
			goto st596
		case 597:
			goto st597
		case 155:
			goto st155
		case 598:
			goto st598
		case 599:
			goto st599
		case 600:
			goto st600
		case 601:
			goto st601
		case 156:
			goto st156
		case 602:
			goto st602
		case 603:
			goto st603
		case 604:
			goto st604
		case 605:
			goto st605
		case 606:
			goto st606
		}

		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof
		}
	_resume:
		switch lex.cs {
		case 157:
			goto st_case_157
		case 158:
			goto st_case_158
		case 1:
			goto st_case_1
		case 159:
			goto st_case_159
		case 160:
			goto st_case_160
		case 161:
			goto st_case_161
		case 162:
			goto st_case_162
		case 163:
			goto st_case_163
		case 164:
			goto st_case_164
		case 165:
			goto st_case_165
		case 2:
			goto st_case_2
		case 3:
			goto st_case_3
		case 4:
			goto st_case_4
		case 166:
			goto st_case_166
		case 5:
			goto st_case_5
		case 167:
			goto st_case_167
		case 168:
			goto st_case_168
		case 169:
			goto st_case_169
		case 6:
			goto st_case_6
		case 170:
			goto st_case_170
		case 171:
			goto st_case_171
		case 172:
			goto st_case_172
		case 173:
			goto st_case_173
		case 7:
			goto st_case_7
		case 8:
			goto st_case_8
		case 9:
			goto st_case_9
		case 10:
			goto st_case_10
		case 174:
			goto st_case_174
		case 175:
			goto st_case_175
		case 176:
			goto st_case_176
		case 177:
			goto st_case_177
		case 178:
			goto st_case_178
		case 179:
			goto st_case_179
		case 180:
			goto st_case_180
		case 181:
			goto st_case_181
		case 182:
			goto st_case_182
		case 183:
			goto st_case_183
		case 184:
			goto st_case_184
		case 185:
			goto st_case_185
		case 11:
			goto st_case_11
		case 186:
			goto st_case_186
		case 12:
			goto st_case_12
		case 187:
			goto st_case_187
		case 13:
			goto st_case_13
		case 14:
			goto st_case_14
		case 188:
			goto st_case_188
		case 15:
			goto st_case_15
		case 16:
			goto st_case_16
		case 17:
			goto st_case_17
		case 18:
			goto st_case_18
		case 19:
			goto st_case_19
		case 20:
			goto st_case_20
		case 21:
			goto st_case_21
		case 22:
			goto st_case_22
		case 23:
			goto st_case_23
		case 24:
			goto st_case_24
		case 25:
			goto st_case_25
		case 26:
			goto st_case_26
		case 27:
			goto st_case_27
		case 28:
			goto st_case_28
		case 29:
			goto st_case_29
		case 30:
			goto st_case_30
		case 31:
			goto st_case_31
		case 32:
			goto st_case_32
		case 33:
			goto st_case_33
		case 34:
			goto st_case_34
		case 35:
			goto st_case_35
		case 36:
			goto st_case_36
		case 37:
			goto st_case_37
		case 38:
			goto st_case_38
		case 39:
			goto st_case_39
		case 40:
			goto st_case_40
		case 41:
			goto st_case_41
		case 42:
			goto st_case_42
		case 43:
			goto st_case_43
		case 44:
			goto st_case_44
		case 45:
			goto st_case_45
		case 46:
			goto st_case_46
		case 47:
			goto st_case_47
		case 48:
			goto st_case_48
		case 49:
			goto st_case_49
		case 50:
			goto st_case_50
		case 51:
			goto st_case_51
		case 52:
			goto st_case_52
		case 53:
			goto st_case_53
		case 54:
			goto st_case_54
		case 55:
			goto st_case_55
		case 56:
			goto st_case_56
		case 57:
			goto st_case_57
		case 58:
			goto st_case_58
		case 59:
			goto st_case_59
		case 60:
			goto st_case_60
		case 61:
			goto st_case_61
		case 62:
			goto st_case_62
		case 63:
			goto st_case_63
		case 64:
			goto st_case_64
		case 65:
			goto st_case_65
		case 66:
			goto st_case_66
		case 67:
			goto st_case_67
		case 68:
			goto st_case_68
		case 69:
			goto st_case_69
		case 189:
			goto st_case_189
		case 190:
			goto st_case_190
		case 191:
			goto st_case_191
		case 192:
			goto st_case_192
		case 193:
			goto st_case_193
		case 70:
			goto st_case_70
		case 194:
			goto st_case_194
		case 71:
			goto st_case_71
		case 72:
			goto st_case_72
		case 195:
			goto st_case_195
		case 73:
			goto st_case_73
		case 196:
			goto st_case_196
		case 74:
			goto st_case_74
		case 75:
			goto st_case_75
		case 76:
			goto st_case_76
		case 197:
			goto st_case_197
		case 198:
			goto st_case_198
		case 199:
			goto st_case_199
		case 77:
			goto st_case_77
		case 78:
			goto st_case_78
		case 200:
			goto st_case_200
		case 79:
			goto st_case_79
		case 201:
			goto st_case_201
		case 80:
			goto st_case_80
		case 202:
			goto st_case_202
		case 203:
			goto st_case_203
		case 204:
			goto st_case_204
		case 81:
			goto st_case_81
		case 82:
			goto st_case_82
		case 83:
			goto st_case_83
		case 84:
			goto st_case_84
		case 205:
			goto st_case_205
		case 206:
			goto st_case_206
		case 85:
			goto st_case_85
		case 207:
			goto st_case_207
		case 208:
			goto st_case_208
		case 86:
			goto st_case_86
		case 87:
			goto st_case_87
		case 88:
			goto st_case_88
		case 89:
			goto st_case_89
		case 209:
			goto st_case_209
		case 90:
			goto st_case_90
		case 91:
			goto st_case_91
		case 92:
			goto st_case_92
		case 93:
			goto st_case_93
		case 210:
			goto st_case_210
		case 211:
			goto st_case_211
		case 212:
			goto st_case_212
		case 213:
			goto st_case_213
		case 214:
			goto st_case_214
		case 215:
			goto st_case_215
		case 94:
			goto st_case_94
		case 216:
			goto st_case_216
		case 217:
			goto st_case_217
		case 95:
			goto st_case_95
		case 218:
			goto st_case_218
		case 219:
			goto st_case_219
		case 220:
			goto st_case_220
		case 96:
			goto st_case_96
		case 221:
			goto st_case_221
		case 222:
			goto st_case_222
		case 223:
			goto st_case_223
		case 224:
			goto st_case_224
		case 225:
			goto st_case_225
		case 226:
			goto st_case_226
		case 227:
			goto st_case_227
		case 228:
			goto st_case_228
		case 229:
			goto st_case_229
		case 230:
			goto st_case_230
		case 231:
			goto st_case_231
		case 232:
			goto st_case_232
		case 97:
			goto st_case_97
		case 98:
			goto st_case_98
		case 233:
			goto st_case_233
		case 234:
			goto st_case_234
		case 235:
			goto st_case_235
		case 236:
			goto st_case_236
		case 237:
			goto st_case_237
		case 238:
			goto st_case_238
		case 239:
			goto st_case_239
		case 240:
			goto st_case_240
		case 241:
			goto st_case_241
		case 242:
			goto st_case_242
		case 243:
			goto st_case_243
		case 244:
			goto st_case_244
		case 245:
			goto st_case_245
		case 246:
			goto st_case_246
		case 247:
			goto st_case_247
		case 248:
			goto st_case_248
		case 249:
			goto st_case_249
		case 250:
			goto st_case_250
		case 251:
			goto st_case_251
		case 252:
			goto st_case_252
		case 253:
			goto st_case_253
		case 254:
			goto st_case_254
		case 255:
			goto st_case_255
		case 256:
			goto st_case_256
		case 257:
			goto st_case_257
		case 258:
			goto st_case_258
		case 259:
			goto st_case_259
		case 260:
			goto st_case_260
		case 261:
			goto st_case_261
		case 262:
			goto st_case_262
		case 263:
			goto st_case_263
		case 264:
			goto st_case_264
		case 265:
			goto st_case_265
		case 266:
			goto st_case_266
		case 267:
			goto st_case_267
		case 268:
			goto st_case_268
		case 269:
			goto st_case_269
		case 270:
			goto st_case_270
		case 271:
			goto st_case_271
		case 272:
			goto st_case_272
		case 273:
			goto st_case_273
		case 274:
			goto st_case_274
		case 275:
			goto st_case_275
		case 276:
			goto st_case_276
		case 277:
			goto st_case_277
		case 278:
			goto st_case_278
		case 279:
			goto st_case_279
		case 280:
			goto st_case_280
		case 281:
			goto st_case_281
		case 282:
			goto st_case_282
		case 283:
			goto st_case_283
		case 284:
			goto st_case_284
		case 285:
			goto st_case_285
		case 286:
			goto st_case_286
		case 287:
			goto st_case_287
		case 288:
			goto st_case_288
		case 289:
			goto st_case_289
		case 290:
			goto st_case_290
		case 291:
			goto st_case_291
		case 292:
			goto st_case_292
		case 293:
			goto st_case_293
		case 294:
			goto st_case_294
		case 295:
			goto st_case_295
		case 296:
			goto st_case_296
		case 297:
			goto st_case_297
		case 298:
			goto st_case_298
		case 299:
			goto st_case_299
		case 300:
			goto st_case_300
		case 301:
			goto st_case_301
		case 302:
			goto st_case_302
		case 303:
			goto st_case_303
		case 304:
			goto st_case_304
		case 305:
			goto st_case_305
		case 306:
			goto st_case_306
		case 307:
			goto st_case_307
		case 308:
			goto st_case_308
		case 309:
			goto st_case_309
		case 310:
			goto st_case_310
		case 311:
			goto st_case_311
		case 99:
			goto st_case_99
		case 100:
			goto st_case_100
		case 101:
			goto st_case_101
		case 102:
			goto st_case_102
		case 103:
			goto st_case_103
		case 104:
			goto st_case_104
		case 105:
			goto st_case_105
		case 106:
			goto st_case_106
		case 312:
			goto st_case_312
		case 107:
			goto st_case_107
		case 108:
			goto st_case_108
		case 109:
			goto st_case_109
		case 110:
			goto st_case_110
		case 111:
			goto st_case_111
		case 313:
			goto st_case_313
		case 112:
			goto st_case_112
		case 113:
			goto st_case_113
		case 114:
			goto st_case_114
		case 115:
			goto st_case_115
		case 116:
			goto st_case_116
		case 117:
			goto st_case_117
		case 118:
			goto st_case_118
		case 314:
			goto st_case_314
		case 315:
			goto st_case_315
		case 316:
			goto st_case_316
		case 317:
			goto st_case_317
		case 318:
			goto st_case_318
		case 319:
			goto st_case_319
		case 320:
			goto st_case_320
		case 321:
			goto st_case_321
		case 322:
			goto st_case_322
		case 323:
			goto st_case_323
		case 324:
			goto st_case_324
		case 325:
			goto st_case_325
		case 326:
			goto st_case_326
		case 327:
			goto st_case_327
		case 328:
			goto st_case_328
		case 329:
			goto st_case_329
		case 330:
			goto st_case_330
		case 331:
			goto st_case_331
		case 332:
			goto st_case_332
		case 333:
			goto st_case_333
		case 334:
			goto st_case_334
		case 335:
			goto st_case_335
		case 336:
			goto st_case_336
		case 337:
			goto st_case_337
		case 338:
			goto st_case_338
		case 339:
			goto st_case_339
		case 340:
			goto st_case_340
		case 341:
			goto st_case_341
		case 342:
			goto st_case_342
		case 343:
			goto st_case_343
		case 344:
			goto st_case_344
		case 345:
			goto st_case_345
		case 346:
			goto st_case_346
		case 347:
			goto st_case_347
		case 348:
			goto st_case_348
		case 349:
			goto st_case_349
		case 350:
			goto st_case_350
		case 351:
			goto st_case_351
		case 352:
			goto st_case_352
		case 353:
			goto st_case_353
		case 354:
			goto st_case_354
		case 355:
			goto st_case_355
		case 356:
			goto st_case_356
		case 357:
			goto st_case_357
		case 358:
			goto st_case_358
		case 359:
			goto st_case_359
		case 360:
			goto st_case_360
		case 361:
			goto st_case_361
		case 362:
			goto st_case_362
		case 363:
			goto st_case_363
		case 364:
			goto st_case_364
		case 365:
			goto st_case_365
		case 366:
			goto st_case_366
		case 367:
			goto st_case_367
		case 368:
			goto st_case_368
		case 369:
			goto st_case_369
		case 370:
			goto st_case_370
		case 371:
			goto st_case_371
		case 372:
			goto st_case_372
		case 373:
			goto st_case_373
		case 374:
			goto st_case_374
		case 375:
			goto st_case_375
		case 376:
			goto st_case_376
		case 377:
			goto st_case_377
		case 378:
			goto st_case_378
		case 379:
			goto st_case_379
		case 380:
			goto st_case_380
		case 381:
			goto st_case_381
		case 382:
			goto st_case_382
		case 383:
			goto st_case_383
		case 384:
			goto st_case_384
		case 385:
			goto st_case_385
		case 386:
			goto st_case_386
		case 387:
			goto st_case_387
		case 388:
			goto st_case_388
		case 389:
			goto st_case_389
		case 390:
			goto st_case_390
		case 391:
			goto st_case_391
		case 392:
			goto st_case_392
		case 393:
			goto st_case_393
		case 394:
			goto st_case_394
		case 119:
			goto st_case_119
		case 395:
			goto st_case_395
		case 396:
			goto st_case_396
		case 397:
			goto st_case_397
		case 398:
			goto st_case_398
		case 399:
			goto st_case_399
		case 400:
			goto st_case_400
		case 401:
			goto st_case_401
		case 402:
			goto st_case_402
		case 403:
			goto st_case_403
		case 404:
			goto st_case_404
		case 405:
			goto st_case_405
		case 120:
			goto st_case_120
		case 121:
			goto st_case_121
		case 122:
			goto st_case_122
		case 123:
			goto st_case_123
		case 406:
			goto st_case_406
		case 407:
			goto st_case_407
		case 408:
			goto st_case_408
		case 409:
			goto st_case_409
		case 410:
			goto st_case_410
		case 411:
			goto st_case_411
		case 412:
			goto st_case_412
		case 124:
			goto st_case_124
		case 125:
			goto st_case_125
		case 126:
			goto st_case_126
		case 127:
			goto st_case_127
		case 413:
			goto st_case_413
		case 414:
			goto st_case_414
		case 415:
			goto st_case_415
		case 416:
			goto st_case_416
		case 417:
			goto st_case_417
		case 128:
			goto st_case_128
		case 129:
			goto st_case_129
		case 130:
			goto st_case_130
		case 131:
			goto st_case_131
		case 418:
			goto st_case_418
		case 419:
			goto st_case_419
		case 420:
			goto st_case_420
		case 421:
			goto st_case_421
		case 422:
			goto st_case_422
		case 423:
			goto st_case_423
		case 424:
			goto st_case_424
		case 425:
			goto st_case_425
		case 426:
			goto st_case_426
		case 427:
			goto st_case_427
		case 428:
			goto st_case_428
		case 429:
			goto st_case_429
		case 430:
			goto st_case_430
		case 431:
			goto st_case_431
		case 432:
			goto st_case_432
		case 433:
			goto st_case_433
		case 434:
			goto st_case_434
		case 435:
			goto st_case_435
		case 436:
			goto st_case_436
		case 437:
			goto st_case_437
		case 438:
			goto st_case_438
		case 439:
			goto st_case_439
		case 440:
			goto st_case_440
		case 441:
			goto st_case_441
		case 442:
			goto st_case_442
		case 443:
			goto st_case_443
		case 444:
			goto st_case_444
		case 445:
			goto st_case_445
		case 446:
			goto st_case_446
		case 447:
			goto st_case_447
		case 448:
			goto st_case_448
		case 449:
			goto st_case_449
		case 450:
			goto st_case_450
		case 451:
			goto st_case_451
		case 452:
			goto st_case_452
		case 453:
			goto st_case_453
		case 454:
			goto st_case_454
		case 455:
			goto st_case_455
		case 456:
			goto st_case_456
		case 457:
			goto st_case_457
		case 458:
			goto st_case_458
		case 459:
			goto st_case_459
		case 460:
			goto st_case_460
		case 461:
			goto st_case_461
		case 462:
			goto st_case_462
		case 463:
			goto st_case_463
		case 464:
			goto st_case_464
		case 465:
			goto st_case_465
		case 466:
			goto st_case_466
		case 467:
			goto st_case_467
		case 468:
			goto st_case_468
		case 469:
			goto st_case_469
		case 470:
			goto st_case_470
		case 132:
			goto st_case_132
		case 133:
			goto st_case_133
		case 134:
			goto st_case_134
		case 135:
			goto st_case_135
		case 136:
			goto st_case_136
		case 137:
			goto st_case_137
		case 471:
			goto st_case_471
		case 472:
			goto st_case_472
		case 138:
			goto st_case_138
		case 473:
			goto st_case_473
		case 474:
			goto st_case_474
		case 475:
			goto st_case_475
		case 476:
			goto st_case_476
		case 477:
			goto st_case_477
		case 478:
			goto st_case_478
		case 479:
			goto st_case_479
		case 480:
			goto st_case_480
		case 481:
			goto st_case_481
		case 482:
			goto st_case_482
		case 483:
			goto st_case_483
		case 484:
			goto st_case_484
		case 485:
			goto st_case_485
		case 486:
			goto st_case_486
		case 487:
			goto st_case_487
		case 488:
			goto st_case_488
		case 489:
			goto st_case_489
		case 490:
			goto st_case_490
		case 491:
			goto st_case_491
		case 492:
			goto st_case_492
		case 493:
			goto st_case_493
		case 494:
			goto st_case_494
		case 495:
			goto st_case_495
		case 496:
			goto st_case_496
		case 497:
			goto st_case_497
		case 498:
			goto st_case_498
		case 499:
			goto st_case_499
		case 500:
			goto st_case_500
		case 501:
			goto st_case_501
		case 502:
			goto st_case_502
		case 503:
			goto st_case_503
		case 504:
			goto st_case_504
		case 505:
			goto st_case_505
		case 506:
			goto st_case_506
		case 507:
			goto st_case_507
		case 508:
			goto st_case_508
		case 509:
			goto st_case_509
		case 510:
			goto st_case_510
		case 511:
			goto st_case_511
		case 512:
			goto st_case_512
		case 513:
			goto st_case_513
		case 514:
			goto st_case_514
		case 515:
			goto st_case_515
		case 516:
			goto st_case_516
		case 517:
			goto st_case_517
		case 518:
			goto st_case_518
		case 519:
			goto st_case_519
		case 520:
			goto st_case_520
		case 521:
			goto st_case_521
		case 522:
			goto st_case_522
		case 523:
			goto st_case_523
		case 524:
			goto st_case_524
		case 525:
			goto st_case_525
		case 526:
			goto st_case_526
		case 527:
			goto st_case_527
		case 528:
			goto st_case_528
		case 529:
			goto st_case_529
		case 530:
			goto st_case_530
		case 531:
			goto st_case_531
		case 532:
			goto st_case_532
		case 533:
			goto st_case_533
		case 534:
			goto st_case_534
		case 535:
			goto st_case_535
		case 536:
			goto st_case_536
		case 537:
			goto st_case_537
		case 538:
			goto st_case_538
		case 539:
			goto st_case_539
		case 540:
			goto st_case_540
		case 541:
			goto st_case_541
		case 542:
			goto st_case_542
		case 139:
			goto st_case_139
		case 543:
			goto st_case_543
		case 544:
			goto st_case_544
		case 545:
			goto st_case_545
		case 140:
			goto st_case_140
		case 546:
			goto st_case_546
		case 547:
			goto st_case_547
		case 0:
			goto st_case_0
		case 548:
			goto st_case_548
		case 549:
			goto st_case_549
		case 550:
			goto st_case_550
		case 551:
			goto st_case_551
		case 552:
			goto st_case_552
		case 141:
			goto st_case_141
		case 553:
			goto st_case_553
		case 554:
			goto st_case_554
		case 555:
			goto st_case_555
		case 556:
			goto st_case_556
		case 557:
			goto st_case_557
		case 558:
			goto st_case_558
		case 142:
			goto st_case_142
		case 143:
			goto st_case_143
		case 559:
			goto st_case_559
		case 560:
			goto st_case_560
		case 561:
			goto st_case_561
		case 562:
			goto st_case_562
		case 563:
			goto st_case_563
		case 564:
			goto st_case_564
		case 144:
			goto st_case_144
		case 145:
			goto st_case_145
		case 565:
			goto st_case_565
		case 566:
			goto st_case_566
		case 567:
			goto st_case_567
		case 568:
			goto st_case_568
		case 569:
			goto st_case_569
		case 570:
			goto st_case_570
		case 571:
			goto st_case_571
		case 572:
			goto st_case_572
		case 573:
			goto st_case_573
		case 574:
			goto st_case_574
		case 575:
			goto st_case_575
		case 146:
			goto st_case_146
		case 576:
			goto st_case_576
		case 147:
			goto st_case_147
		case 148:
			goto st_case_148
		case 577:
			goto st_case_577
		case 578:
			goto st_case_578
		case 579:
			goto st_case_579
		case 580:
			goto st_case_580
		case 581:
			goto st_case_581
		case 582:
			goto st_case_582
		case 583:
			goto st_case_583
		case 584:
			goto st_case_584
		case 149:
			goto st_case_149
		case 150:
			goto st_case_150
		case 585:
			goto st_case_585
		case 151:
			goto st_case_151
		case 586:
			goto st_case_586
		case 152:
			goto st_case_152
		case 587:
			goto st_case_587
		case 588:
			goto st_case_588
		case 589:
			goto st_case_589
		case 590:
			goto st_case_590
		case 153:
			goto st_case_153
		case 591:
			goto st_case_591
		case 592:
			goto st_case_592
		case 593:
			goto st_case_593
		case 154:
			goto st_case_154
		case 594:
			goto st_case_594
		case 595:
			goto st_case_595
		case 596:
			goto st_case_596
		case 597:
			goto st_case_597
		case 155:
			goto st_case_155
		case 598:
			goto st_case_598
		case 599:
			goto st_case_599
		case 600:
			goto st_case_600
		case 601:
			goto st_case_601
		case 156:
			goto st_case_156
		case 602:
			goto st_case_602
		case 603:
			goto st_case_603
		case 604:
			goto st_case_604
		case 605:
			goto st_case_605
		case 606:
			goto st_case_606
		}
		goto st_out
	tr0:
		lex.cs = 157
		// line internal/php8/scanner.rl:135
		(lex.p) = (lex.te) - 1
		{
			lex.cs = 160
			lex.ungetCnt(1)
		}
		goto _again
	tr242:
		lex.cs = 157
		// line internal/php8/scanner.rl:135
		lex.te = (lex.p) + 1
		{
			lex.cs = 160
			lex.ungetCnt(1)
		}
		goto _again
	tr244:
		lex.cs = 157
		// line internal/php8/scanner.rl:135
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.cs = 160
			lex.ungetCnt(1)
		}
		goto _again
	tr245:
		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:132
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.addFreeFloatingToken(tkn, token.T_COMMENT, lex.ts, lex.te)
		}
		goto st157
	st157:
		// line NONE:1
		lex.ts = 0

		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof157
		}
	st_case_157:
		// line NONE:1
		lex.ts = (lex.p)

		// line internal/php8/scanner.go:2557
		if lex.data[(lex.p)] == 35 {
			goto tr243
		}
		goto tr242
	tr243:
		// line NONE:1
		lex.te = (lex.p) + 1

		goto st158
	st158:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof158
		}
	st_case_158:
		// line internal/php8/scanner.go:2572
		if lex.data[(lex.p)] == 33 {
			goto st1
		}
		goto tr244
	tr3:
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st1
	st1:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof1
		}
	st_case_1:
		// line internal/php8/scanner.go:2594
		switch lex.data[(lex.p)] {
		case 10:
			goto tr2
		case 13:
			goto tr3
		}
		goto st1
	tr2:
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st159
	st159:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof159
		}
	st_case_159:
		// line internal/php8/scanner.go:2619
		goto tr245
	tr4:
		lex.cs = 160
		// line internal/php8/scanner.rl:148
		(lex.p) = (lex.te) - 1
		{
			lex.addFreeFloatingToken(tkn, token.T_OPEN_TAG, lex.ts, lex.te)
			lex.cs = 167
		}
		goto _again
	tr7:
		lex.cs = 160
		// line internal/php8/scanner.rl:152
		lex.te = (lex.p) + 1
		{
			lex.ungetCnt(lex.te - lex.ts - 5)
			lex.addFreeFloatingToken(tkn, token.T_OPEN_TAG, lex.ts, lex.ts+5)
			lex.cs = 167
		}
		goto _again
	tr250:
		// line internal/php8/scanner.rl:142
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.ungetStr("<")
			lex.setTokenPosition(tkn)
			tok = token.T_INLINE_HTML
			{
				(lex.p)++
				lex.cs = 160
				goto _out
			}
		}
		goto st160
	tr252:
		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:142
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.ungetStr("<")
			lex.setTokenPosition(tkn)
			tok = token.T_INLINE_HTML
			{
				(lex.p)++
				lex.cs = 160
				goto _out
			}
		}
		goto st160
	tr258:
		lex.cs = 160
		// line internal/php8/scanner.rl:148
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.addFreeFloatingToken(tkn, token.T_OPEN_TAG, lex.ts, lex.te)
			lex.cs = 167
		}
		goto _again
	tr259:
		lex.cs = 160
		// line internal/php8/scanner.rl:157
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_ECHO
			lex.cs = 167
			{
				(lex.p)++
				goto _out
			}
		}
		goto _again
	tr261:
		lex.cs = 160
		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:152
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.ungetCnt(lex.te - lex.ts - 5)
			lex.addFreeFloatingToken(tkn, token.T_OPEN_TAG, lex.ts, lex.ts+5)
			lex.cs = 167
		}
		goto _again
	st160:
		// line NONE:1
		lex.ts = 0

		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof160
		}
	st_case_160:
		// line NONE:1
		lex.ts = (lex.p)

		// line internal/php8/scanner.go:2709
		switch lex.data[(lex.p)] {
		case 10:
			goto tr247
		case 13:
			goto tr248
		case 60:
			goto st164
		}
		goto st161
	tr248:
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st161
	tr253:
		// line internal/php8/scanner.rl:54

		goto st161
	tr255:
		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st161
	st161:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof161
		}
	st_case_161:
		// line internal/php8/scanner.go:2754
		switch lex.data[(lex.p)] {
		case 10:
			goto tr247
		case 13:
			goto tr248
		case 60:
			goto st163
		}
		goto st161
	tr247:
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st162
	tr254:
		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st162
	st162:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof162
		}
	st_case_162:
		// line internal/php8/scanner.go:2795
		switch lex.data[(lex.p)] {
		case 10:
			goto tr254
		case 13:
			goto tr255
		case 60:
			goto tr256
		}
		goto tr253
	tr256:
		// line internal/php8/scanner.rl:54

		goto st163
	st163:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof163
		}
	st_case_163:
		// line internal/php8/scanner.go:2814
		switch lex.data[(lex.p)] {
		case 10:
			goto tr247
		case 13:
			goto tr248
		case 60:
			goto st163
		case 63:
			goto tr250
		}
		goto st161
	st164:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof164
		}
	st_case_164:
		switch lex.data[(lex.p)] {
		case 10:
			goto tr247
		case 13:
			goto tr248
		case 60:
			goto st163
		case 63:
			goto tr257
		}
		goto st161
	tr257:
		// line NONE:1
		lex.te = (lex.p) + 1

		goto st165
	st165:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof165
		}
	st_case_165:
		// line internal/php8/scanner.go:2852
		switch lex.data[(lex.p)] {
		case 61:
			goto tr259
		case 80:
			goto st2
		case 112:
			goto st2
		}
		goto tr258
	st2:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof2
		}
	st_case_2:
		switch lex.data[(lex.p)] {
		case 72:
			goto st3
		case 104:
			goto st3
		}
		goto tr4
	st3:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof3
		}
	st_case_3:
		switch lex.data[(lex.p)] {
		case 80:
			goto st4
		case 112:
			goto st4
		}
		goto tr4
	st4:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof4
		}
	st_case_4:
		switch lex.data[(lex.p)] {
		case 9:
			goto tr7
		case 10:
			goto tr8
		case 13:
			goto tr9
		case 32:
			goto tr7
		}
		goto tr4
	tr8:
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st166
	st166:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof166
		}
	st_case_166:
		// line internal/php8/scanner.go:2919
		goto tr261
	tr9:
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st5
	st5:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof5
		}
	st_case_5:
		// line internal/php8/scanner.go:2938
		if lex.data[(lex.p)] == 10 {
			goto tr8
		}
		goto tr4
	tr10:
		// line internal/php8/scanner.rl:166
		(lex.p) = (lex.te) - 1
		{
			lex.addFreeFloatingToken(tkn, token.T_WHITESPACE, lex.ts, lex.te)
		}
		goto st167
	tr12:
		lex.cs = 167
		// line internal/php8/scanner.rl:415
		(lex.p) = (lex.te) - 1
		{
			lex.setTokenPosition(tkn)
			tok = token.ID(int('"'))
			lex.cs = 564
			{
				(lex.p)++
				goto _out
			}
		}
		goto _again
	tr15:
		// line internal/php8/scanner.rl:394
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_CONSTANT_ENCAPSED_STRING
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr19:
		// line internal/php8/scanner.rl:382
		(lex.p) = (lex.te) - 1
		{
			lex.ungetWhile('&')
			lex.setTokenPosition(tkn)
			tok = token.T_AMPERSAND_NOT_FOLLOWED_BY_VAR_OR_VARARG
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr20:
		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:382
		lex.te = (lex.p) + 1
		{
			lex.ungetWhile('&')
			lex.setTokenPosition(tkn)
			tok = token.T_AMPERSAND_NOT_FOLLOWED_BY_VAR_OR_VARARG
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr24:
		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:380
		lex.te = (lex.p) + 1
		{
			lex.ungetWhile('&')
			lex.setTokenPosition(tkn)
			tok = token.T_AMPERSAND_FOLLOWED_BY_VAR_OR_VARARG
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr26:
		// line internal/php8/scanner.rl:381
		lex.te = (lex.p) + 1
		{
			lex.ungetWhile('&')
			lex.setTokenPosition(tkn)
			tok = token.T_AMPERSAND_FOLLOWED_BY_VAR_OR_VARARG
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr27:
		lex.cs = 167
		// line NONE:1
		switch lex.act {
		case 10:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_DNUMBER
				{
					(lex.p)++
					goto _out
				}
			}
		case 11:
			{
				(lex.p) = (lex.te) - 1

				s := strings.ReplaceAll(string(lex.data[lex.ts+2:lex.te]), "_", "")
				_, err := strconv.ParseInt(s, 2, 0)

				if err == nil {
					lex.setTokenPosition(tkn)
					tok = token.T_LNUMBER
					{
						(lex.p)++
						goto _out
					}
				}

				lex.setTokenPosition(tkn)
				tok = token.T_DNUMBER
				{
					(lex.p)++
					goto _out
				}
			}
		case 12:
			{
				(lex.p) = (lex.te) - 1

				base := 10
				if lex.data[lex.ts] == '0' {
					base = 8
				}

				s := strings.ReplaceAll(string(lex.data[lex.ts:lex.te]), "_", "")
				_, err := strconv.ParseInt(s, base, 0)

				if err == nil {
					lex.setTokenPosition(tkn)
					tok = token.T_LNUMBER
					{
						(lex.p)++
						goto _out
					}
				}

				lex.setTokenPosition(tkn)
				tok = token.T_DNUMBER
				{
					(lex.p)++
					goto _out
				}
			}
		case 13:
			{
				(lex.p) = (lex.te) - 1

				s := strings.ReplaceAll(string(lex.data[lex.ts+2:lex.te]), "_", "")
				_, err := strconv.ParseInt(s, 16, 0)

				if err == nil {
					lex.setTokenPosition(tkn)
					tok = token.T_LNUMBER
					{
						(lex.p)++
						goto _out
					}
				}

				lex.setTokenPosition(tkn)
				tok = token.T_DNUMBER
				{
					(lex.p)++
					goto _out
				}
			}
		case 14:
			{
				(lex.p) = (lex.te) - 1

				s := strings.ReplaceAll(string(lex.data[lex.ts+2:lex.te]), "_", "")
				_, err := strconv.ParseInt(s, 8, 0)

				if err == nil {
					lex.setTokenPosition(tkn)
					tok = token.T_LNUMBER
					{
						(lex.p)++
						goto _out
					}
				}

				lex.setTokenPosition(tkn)
				tok = token.T_DNUMBER
				{
					(lex.p)++
					goto _out
				}
			}
		case 15:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_NAME_RELATIVE
				{
					(lex.p)++
					goto _out
				}
			}
		case 16:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_NAME_QUALIFIED
				{
					(lex.p)++
					goto _out
				}
			}
		case 19:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_ABSTRACT
				{
					(lex.p)++
					goto _out
				}
			}
		case 20:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_ARRAY
				{
					(lex.p)++
					goto _out
				}
			}
		case 21:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_AS
				{
					(lex.p)++
					goto _out
				}
			}
		case 22:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_BREAK
				{
					(lex.p)++
					goto _out
				}
			}
		case 23:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_CALLABLE
				{
					(lex.p)++
					goto _out
				}
			}
		case 24:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_CASE
				{
					(lex.p)++
					goto _out
				}
			}
		case 25:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_CATCH
				{
					(lex.p)++
					goto _out
				}
			}
		case 26:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_CLASS
				{
					(lex.p)++
					goto _out
				}
			}
		case 27:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_CLONE
				{
					(lex.p)++
					goto _out
				}
			}
		case 28:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_CONST
				{
					(lex.p)++
					goto _out
				}
			}
		case 29:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_CONTINUE
				{
					(lex.p)++
					goto _out
				}
			}
		case 30:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_DECLARE
				{
					(lex.p)++
					goto _out
				}
			}
		case 31:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_DEFAULT
				{
					(lex.p)++
					goto _out
				}
			}
		case 32:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_DO
				{
					(lex.p)++
					goto _out
				}
			}
		case 33:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_ECHO
				{
					(lex.p)++
					goto _out
				}
			}
		case 34:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_ELSE
				{
					(lex.p)++
					goto _out
				}
			}
		case 35:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_ELSEIF
				{
					(lex.p)++
					goto _out
				}
			}
		case 36:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_EMPTY
				{
					(lex.p)++
					goto _out
				}
			}
		case 37:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_ENDDECLARE
				{
					(lex.p)++
					goto _out
				}
			}
		case 38:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_ENDFOR
				{
					(lex.p)++
					goto _out
				}
			}
		case 39:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_ENDFOREACH
				{
					(lex.p)++
					goto _out
				}
			}
		case 40:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_ENDIF
				{
					(lex.p)++
					goto _out
				}
			}
		case 41:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_ENDSWITCH
				{
					(lex.p)++
					goto _out
				}
			}
		case 42:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_ENDWHILE
				{
					(lex.p)++
					goto _out
				}
			}
		case 45:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_EVAL
				{
					(lex.p)++
					goto _out
				}
			}
		case 46:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_EXIT
				{
					(lex.p)++
					goto _out
				}
			}
		case 47:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_EXTENDS
				{
					(lex.p)++
					goto _out
				}
			}
		case 48:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_FINAL
				{
					(lex.p)++
					goto _out
				}
			}
		case 49:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_FINALLY
				{
					(lex.p)++
					goto _out
				}
			}
		case 50:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_FOR
				{
					(lex.p)++
					goto _out
				}
			}
		case 51:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_FOREACH
				{
					(lex.p)++
					goto _out
				}
			}
		case 52:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_FUNCTION
				{
					(lex.p)++
					goto _out
				}
			}
		case 53:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_FN
				{
					(lex.p)++
					goto _out
				}
			}
		case 54:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_GLOBAL
				{
					(lex.p)++
					goto _out
				}
			}
		case 55:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_GOTO
				{
					(lex.p)++
					goto _out
				}
			}
		case 56:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_IF
				{
					(lex.p)++
					goto _out
				}
			}
		case 57:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_ISSET
				{
					(lex.p)++
					goto _out
				}
			}
		case 58:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_IMPLEMENTS
				{
					(lex.p)++
					goto _out
				}
			}
		case 59:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_INSTANCEOF
				{
					(lex.p)++
					goto _out
				}
			}
		case 60:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_INSTEADOF
				{
					(lex.p)++
					goto _out
				}
			}
		case 61:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_INTERFACE
				{
					(lex.p)++
					goto _out
				}
			}
		case 62:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_LIST
				{
					(lex.p)++
					goto _out
				}
			}
		case 63:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_NAMESPACE
				{
					(lex.p)++
					goto _out
				}
			}
		case 64:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_PRIVATE
				{
					(lex.p)++
					goto _out
				}
			}
		case 65:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_PUBLIC
				{
					(lex.p)++
					goto _out
				}
			}
		case 66:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_PRINT
				{
					(lex.p)++
					goto _out
				}
			}
		case 67:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_PROTECTED
				{
					(lex.p)++
					goto _out
				}
			}
		case 71:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_RETURN
				{
					(lex.p)++
					goto _out
				}
			}
		case 72:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_READONLY
				{
					(lex.p)++
					goto _out
				}
			}
		case 73:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_STATIC
				{
					(lex.p)++
					goto _out
				}
			}
		case 74:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_SWITCH
				{
					(lex.p)++
					goto _out
				}
			}
		case 75:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_MATCH
				{
					(lex.p)++
					goto _out
				}
			}
		case 76:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_THROW
				{
					(lex.p)++
					goto _out
				}
			}
		case 77:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_TRAIT
				{
					(lex.p)++
					goto _out
				}
			}
		case 78:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_TRY
				{
					(lex.p)++
					goto _out
				}
			}
		case 79:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_UNSET
				{
					(lex.p)++
					goto _out
				}
			}
		case 80:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_USE
				{
					(lex.p)++
					goto _out
				}
			}
		case 81:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_VAR
				{
					(lex.p)++
					goto _out
				}
			}
		case 82:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_WHILE
				{
					(lex.p)++
					goto _out
				}
			}
		case 84:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_YIELD
				{
					(lex.p)++
					goto _out
				}
			}
		case 85:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_INCLUDE
				{
					(lex.p)++
					goto _out
				}
			}
		case 86:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_INCLUDE_ONCE
				{
					(lex.p)++
					goto _out
				}
			}
		case 87:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_REQUIRE
				{
					(lex.p)++
					goto _out
				}
			}
		case 88:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_REQUIRE_ONCE
				{
					(lex.p)++
					goto _out
				}
			}
		case 89:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_CLASS_C
				{
					(lex.p)++
					goto _out
				}
			}
		case 90:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_DIR
				{
					(lex.p)++
					goto _out
				}
			}
		case 91:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_FILE
				{
					(lex.p)++
					goto _out
				}
			}
		case 92:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_FUNC_C
				{
					(lex.p)++
					goto _out
				}
			}
		case 93:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_LINE
				{
					(lex.p)++
					goto _out
				}
			}
		case 94:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_NS_C
				{
					(lex.p)++
					goto _out
				}
			}
		case 95:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_METHOD_C
				{
					(lex.p)++
					goto _out
				}
			}
		case 96:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_TRAIT_C
				{
					(lex.p)++
					goto _out
				}
			}
		case 97:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_HALT_COMPILER
				lex.cs = 591
				{
					(lex.p)++
					goto _out
				}
			}
		case 98:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_NEW
				{
					(lex.p)++
					goto _out
				}
			}
		case 99:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_LOGICAL_AND
				{
					(lex.p)++
					goto _out
				}
			}
		case 100:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_LOGICAL_OR
				{
					(lex.p)++
					goto _out
				}
			}
		case 101:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_LOGICAL_XOR
				{
					(lex.p)++
					goto _out
				}
			}
		case 129:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_SL
				{
					(lex.p)++
					goto _out
				}
			}
		case 154:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_STRING
				{
					(lex.p)++
					goto _out
				}
			}
		case 161:
			{
				(lex.p) = (lex.te) - 1

				c := lex.data[lex.p]
				lex.error(fmt.Sprintf("WARNING: Unexpected character in input: '%c' (ASCII=%d)", c, c))
			}
		}

		goto _again
	tr31:
		// line internal/php8/scanner.rl:374
		(lex.p) = (lex.te) - 1
		{
			lex.setTokenPosition(tkn)
			tok = token.ID(int(lex.data[lex.ts]))
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr46:
		// line internal/php8/scanner.rl:337
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_ARRAY_CAST
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr53:
		// line internal/php8/scanner.rl:343
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_STRING_CAST
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr57:
		// line internal/php8/scanner.rl:338
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_BOOL_CAST
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr65:
		// line internal/php8/scanner.rl:340
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_DOUBLE_CAST
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr72:
		// line internal/php8/scanner.rl:341
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_INT_CAST
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr81:
		// line internal/php8/scanner.rl:342
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_OBJECT_CAST
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr85:
		// line internal/php8/scanner.rl:339
		lex.te = (lex.p) + 1
		{
			lex.error(fmt.Sprintf("The (real) cast has been removed, use (float) instead"))
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr94:
		// line internal/php8/scanner.rl:344
		lex.te = (lex.p) + 1
		{
			lex.error(fmt.Sprintf("The (unset) cast is no longer supported"))
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr95:
		// line internal/php8/scanner.rl:385
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_ELLIPSIS
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr98:
		// line internal/php8/scanner.rl:170
		(lex.p) = (lex.te) - 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_DNUMBER
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr108:
		// line internal/php8/scanner.rl:361
		lex.te = (lex.p) + 1
		{
			isDocComment := false
			if lex.te-lex.ts > 4 && string(lex.data[lex.ts:lex.ts+3]) == "/**" {
				isDocComment = true
			}

			if isDocComment {
				lex.addFreeFloatingToken(tkn, token.T_DOC_COMMENT, lex.ts, lex.te)
			} else {
				lex.addFreeFloatingToken(tkn, token.T_COMMENT, lex.ts, lex.te)
			}
		}
		goto st167
	tr109:
		// line internal/php8/scanner.rl:181
		(lex.p) = (lex.te) - 1
		{
			base := 10
			if lex.data[lex.ts] == '0' {
				base = 8
			}

			s := strings.ReplaceAll(string(lex.data[lex.ts:lex.te]), "_", "")
			_, err := strconv.ParseInt(s, base, 0)

			if err == nil {
				lex.setTokenPosition(tkn)
				tok = token.T_LNUMBER
				{
					(lex.p)++
					lex.cs = 167
					goto _out
				}
			}

			lex.setTokenPosition(tkn)
			tok = token.T_DNUMBER
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr123:
		lex.cs = 167
		// line internal/php8/scanner.rl:168
		(lex.p) = (lex.te) - 1
		{
			lex.setTokenPosition(tkn)
			tok = token.ID(int(';'))
			lex.cs = 160
			{
				(lex.p)++
				goto _out
			}
		}
		goto _again
	tr139:
		lex.cs = 167
		// line internal/php8/scanner.rl:392
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_NULLSAFE_OBJECT_OPERATOR
			lex.cs = 540
			{
				(lex.p)++
				goto _out
			}
		}
		goto _again
	tr140:
		lex.cs = 167
		// line internal/php8/scanner.rl:167
		(lex.p) = (lex.te) - 1
		{
			lex.setTokenPosition(tkn)
			tok = token.ID(int(';'))
			lex.cs = 160
			{
				(lex.p)++
				goto _out
			}
		}
		goto _again
	tr143:
		// line internal/php8/scanner.rl:389
		(lex.p) = (lex.te) - 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_STRING
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr150:
		// line internal/php8/scanner.rl:247
		lex.te = (lex.p) + 1
		{
			lex.ungetCnt(lex.te - lex.ts - 4)
			lex.setTokenPosition(tkn)
			tok = token.T_ENUM
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr158:
		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:247
		lex.te = (lex.p) + 1
		{
			lex.ungetCnt(lex.te - lex.ts - 4)
			lex.setTokenPosition(tkn)
			tok = token.T_ENUM
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr170:
		// line internal/php8/scanner.rl:247
		(lex.p) = (lex.te) - 1
		{
			lex.ungetCnt(lex.te - lex.ts - 4)
			lex.setTokenPosition(tkn)
			tok = token.T_ENUM
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr175:
		// line internal/php8/scanner.rl:246
		lex.te = (lex.p) + 1
		{
			lex.ungetCnt(lex.te - lex.ts - 4)
			lex.setTokenPosition(tkn)
			tok = token.T_STRING
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr183:
		// line internal/php8/scanner.rl:267
		(lex.p) = (lex.te) - 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_PRIVATE
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr187:
		// line internal/php8/scanner.rl:273
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_PRIVATE_SET
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr188:
		// line internal/php8/scanner.rl:270
		(lex.p) = (lex.te) - 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_PROTECTED
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr192:
		// line internal/php8/scanner.rl:272
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_PROTECTED_SET
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr193:
		// line internal/php8/scanner.rl:268
		(lex.p) = (lex.te) - 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_PUBLIC
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr197:
		// line internal/php8/scanner.rl:271
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_PUBLIC_SET
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr198:
		// line internal/php8/scanner.rl:287
		(lex.p) = (lex.te) - 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_YIELD
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr209:
		// line internal/php8/scanner.rl:286
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_YIELD_FROM
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr210:
		// line internal/php8/scanner.rl:219
		(lex.p) = (lex.te) - 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_NAME_FULLY_QUALIFIED
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr262:
		// line internal/php8/scanner.rl:417
		lex.te = (lex.p) + 1
		{
			c := lex.data[lex.p]
			lex.error(fmt.Sprintf("WARNING: Unexpected character in input: '%c' (ASCII=%d)", c, c))
		}
		goto st167
	tr273:
		// line internal/php8/scanner.rl:374
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.ID(int(lex.data[lex.ts]))
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr311:
		lex.cs = 167
		// line internal/php8/scanner.rl:414
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.ID(int('`'))
			lex.cs = 558
			{
				(lex.p)++
				goto _out
			}
		}
		goto _again
	tr312:
		// line internal/php8/scanner.rl:386
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.ID(int('{'))
			lex.call(167, 167)
			goto _out
		}
		goto st167
	tr314:
		// line internal/php8/scanner.rl:387
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.ID(int('}'))
			lex.ret(1)
			goto _out
		}
		goto st167
	tr315:
		// line internal/php8/scanner.rl:166
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.addFreeFloatingToken(tkn, token.T_WHITESPACE, lex.ts, lex.te)
		}
		goto st167
	tr317:
		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:166
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.addFreeFloatingToken(tkn, token.T_WHITESPACE, lex.ts, lex.te)
		}
		goto st167
	tr321:
		// line internal/php8/scanner.rl:417
		lex.te = (lex.p)
		(lex.p)--
		{
			c := lex.data[lex.p]
			lex.error(fmt.Sprintf("WARNING: Unexpected character in input: '%c' (ASCII=%d)", c, c))
		}
		goto st167
	tr322:
		// line internal/php8/scanner.rl:374
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.setTokenPosition(tkn)
			tok = token.ID(int(lex.data[lex.ts]))
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr324:
		// line internal/php8/scanner.rl:323
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.setTokenPosition(tkn)
			tok = token.T_IS_NOT_EQUAL
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr325:
		// line internal/php8/scanner.rl:324
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_IS_NOT_IDENTICAL
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr326:
		lex.cs = 167
		// line internal/php8/scanner.rl:415
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.setTokenPosition(tkn)
			tok = token.ID(int('"'))
			lex.cs = 564
			{
				(lex.p)++
				goto _out
			}
		}
		goto _again
	tr327:
		// line internal/php8/scanner.rl:357
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.addFreeFloatingToken(tkn, token.T_COMMENT, lex.ts, lex.te)
		}
		goto st167
	tr329:
		// line internal/php8/scanner.rl:305
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_ATTRIBUTE
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr332:
		// line internal/php8/scanner.rl:352
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.ungetStr("?>")
			lex.addFreeFloatingToken(tkn, token.T_COMMENT, lex.ts, lex.te)
		}
		goto st167
	tr335:
		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:352
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.ungetStr("?>")
			lex.addFreeFloatingToken(tkn, token.T_COMMENT, lex.ts, lex.te)
		}
		goto st167
	tr339:
		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:347
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.ungetStr("?>")
			lex.addFreeFloatingToken(tkn, token.T_COMMENT, lex.ts, lex.te)
		}
		goto st167
	tr340:
		// line internal/php8/scanner.rl:347
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.ungetStr("?>")
			lex.addFreeFloatingToken(tkn, token.T_COMMENT, lex.ts, lex.te)
		}
		goto st167
	tr342:
		// line internal/php8/scanner.rl:388
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.setTokenPosition(tkn)
			tok = token.T_VARIABLE
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr343:
		// line internal/php8/scanner.rl:318
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_MOD_EQUAL
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr344:
		// line internal/php8/scanner.rl:382
		lex.te = (lex.p) + 1
		{
			lex.ungetWhile('&')
			lex.setTokenPosition(tkn)
			tok = token.T_AMPERSAND_NOT_FOLLOWED_BY_VAR_OR_VARARG
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr348:
		// line internal/php8/scanner.rl:380
		lex.te = (lex.p) + 1
		{
			lex.ungetWhile('&')
			lex.setTokenPosition(tkn)
			tok = token.T_AMPERSAND_FOLLOWED_BY_VAR_OR_VARARG
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr349:
		// line internal/php8/scanner.rl:307
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_BOOLEAN_AND
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr351:
		// line internal/php8/scanner.rl:309
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_AND_EQUAL
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr352:
		// line internal/php8/scanner.rl:382
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.ungetWhile('&')
			lex.setTokenPosition(tkn)
			tok = token.T_AMPERSAND_NOT_FOLLOWED_BY_VAR_OR_VARARG
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr356:
		// line internal/php8/scanner.rl:312
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_MUL_EQUAL
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr357:
		// line internal/php8/scanner.rl:331
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.setTokenPosition(tkn)
			tok = token.T_POW
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr358:
		// line internal/php8/scanner.rl:313
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_POW_EQUAL
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr359:
		// line internal/php8/scanner.rl:320
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_INC
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr360:
		// line internal/php8/scanner.rl:315
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_PLUS_EQUAL
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr361:
		// line internal/php8/scanner.rl:319
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_DEC
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr362:
		// line internal/php8/scanner.rl:316
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_MINUS_EQUAL
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr363:
		lex.cs = 167
		// line internal/php8/scanner.rl:391
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_OBJECT_OPERATOR
			lex.cs = 540
			{
				(lex.p)++
				goto _out
			}
		}
		goto _again
	tr365:
		// line internal/php8/scanner.rl:311
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_CONCAT_EQUAL
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr366:
		// line internal/php8/scanner.rl:170
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.setTokenPosition(tkn)
			tok = token.T_DNUMBER
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr369:
		// line internal/php8/scanner.rl:314
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_DIV_EQUAL
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr370:
		// line internal/php8/scanner.rl:181
		lex.te = (lex.p)
		(lex.p)--
		{
			base := 10
			if lex.data[lex.ts] == '0' {
				base = 8
			}

			s := strings.ReplaceAll(string(lex.data[lex.ts:lex.te]), "_", "")
			_, err := strconv.ParseInt(s, base, 0)

			if err == nil {
				lex.setTokenPosition(tkn)
				tok = token.T_LNUMBER
				{
					(lex.p)++
					lex.cs = 167
					goto _out
				}
			}

			lex.setTokenPosition(tkn)
			tok = token.T_DNUMBER
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr376:
		// line internal/php8/scanner.rl:171
		lex.te = (lex.p)
		(lex.p)--
		{
			s := strings.ReplaceAll(string(lex.data[lex.ts+2:lex.te]), "_", "")
			_, err := strconv.ParseInt(s, 2, 0)

			if err == nil {
				lex.setTokenPosition(tkn)
				tok = token.T_LNUMBER
				{
					(lex.p)++
					lex.cs = 167
					goto _out
				}
			}

			lex.setTokenPosition(tkn)
			tok = token.T_DNUMBER
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr377:
		// line internal/php8/scanner.rl:206
		lex.te = (lex.p)
		(lex.p)--
		{
			s := strings.ReplaceAll(string(lex.data[lex.ts+2:lex.te]), "_", "")
			_, err := strconv.ParseInt(s, 8, 0)

			if err == nil {
				lex.setTokenPosition(tkn)
				tok = token.T_LNUMBER
				{
					(lex.p)++
					lex.cs = 167
					goto _out
				}
			}

			lex.setTokenPosition(tkn)
			tok = token.T_DNUMBER
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr378:
		// line internal/php8/scanner.rl:196
		lex.te = (lex.p)
		(lex.p)--
		{
			s := strings.ReplaceAll(string(lex.data[lex.ts+2:lex.te]), "_", "")
			_, err := strconv.ParseInt(s, 16, 0)

			if err == nil {
				lex.setTokenPosition(tkn)
				tok = token.T_LNUMBER
				{
					(lex.p)++
					lex.cs = 167
					goto _out
				}
			}

			lex.setTokenPosition(tkn)
			tok = token.T_DNUMBER
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr379:
		// line internal/php8/scanner.rl:306
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_PAAMAYIM_NEKUDOTAYIM
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr380:
		lex.cs = 167
		// line internal/php8/scanner.rl:168
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.setTokenPosition(tkn)
			tok = token.ID(int(';'))
			lex.cs = 160
			{
				(lex.p)++
				goto _out
			}
		}
		goto _again
	tr382:
		lex.cs = 167
		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:168
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.setTokenPosition(tkn)
			tok = token.ID(int(';'))
			lex.cs = 160
			{
				(lex.p)++
				goto _out
			}
		}
		goto _again
	tr385:
		// line internal/php8/scanner.rl:323
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_IS_NOT_EQUAL
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr386:
		// line internal/php8/scanner.rl:332
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.setTokenPosition(tkn)
			tok = token.T_SL
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr387:
		// line internal/php8/scanner.rl:327
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_SL_EQUAL
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr388:
		lex.cs = 167
		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:400
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.heredocLabel = lex.data[lblStart:lblEnd]
			lex.setTokenPosition(tkn)
			tok = token.T_START_HEREDOC

			if lex.isHeredocEnd(lex.p + 1) {
				lex.cs = 570
			} else if lex.data[lblStart-1] == '\'' {
				lex.cs = 547
			} else {
				lex.cs = 551
			}
			{
				(lex.p)++
				goto _out
			}
		}
		goto _again
	tr389:
		// line internal/php8/scanner.rl:330
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.setTokenPosition(tkn)
			tok = token.T_IS_SMALLER_OR_EQUAL
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr390:
		// line internal/php8/scanner.rl:322
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_SPACESHIP
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr392:
		// line internal/php8/scanner.rl:321
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_DOUBLE_ARROW
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr393:
		// line internal/php8/scanner.rl:325
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.setTokenPosition(tkn)
			tok = token.T_IS_EQUAL
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr394:
		// line internal/php8/scanner.rl:326
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_IS_IDENTICAL
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr395:
		// line internal/php8/scanner.rl:329
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_IS_GREATER_OR_EQUAL
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr397:
		// line internal/php8/scanner.rl:333
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.setTokenPosition(tkn)
			tok = token.T_SR
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr398:
		// line internal/php8/scanner.rl:328
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_SR_EQUAL
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr402:
		lex.cs = 167
		// line internal/php8/scanner.rl:167
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.setTokenPosition(tkn)
			tok = token.ID(int(';'))
			lex.cs = 160
			{
				(lex.p)++
				goto _out
			}
		}
		goto _again
	tr404:
		lex.cs = 167
		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:167
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.setTokenPosition(tkn)
			tok = token.ID(int(';'))
			lex.cs = 160
			{
				(lex.p)++
				goto _out
			}
		}
		goto _again
	tr405:
		// line internal/php8/scanner.rl:334
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.setTokenPosition(tkn)
			tok = token.T_COALESCE
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr406:
		// line internal/php8/scanner.rl:335
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_COALESCE_EQUAL
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr407:
		// line internal/php8/scanner.rl:389
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.setTokenPosition(tkn)
			tok = token.T_STRING
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr413:
		// line internal/php8/scanner.rl:218
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.setTokenPosition(tkn)
			tok = token.T_NAME_QUALIFIED
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr489:
		// line internal/php8/scanner.rl:237
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.setTokenPosition(tkn)
			tok = token.T_ELSE
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr510:
		// line internal/php8/scanner.rl:241
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.setTokenPosition(tkn)
			tok = token.T_ENDFOR
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr526:
		// line internal/php8/scanner.rl:247
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.ungetCnt(lex.te - lex.ts - 4)
			lex.setTokenPosition(tkn)
			tok = token.T_ENUM
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr543:
		// line internal/php8/scanner.rl:251
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.setTokenPosition(tkn)
			tok = token.T_FINAL
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr547:
		// line internal/php8/scanner.rl:253
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.setTokenPosition(tkn)
			tok = token.T_FOR
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr579:
		// line internal/php8/scanner.rl:288
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.setTokenPosition(tkn)
			tok = token.T_INCLUDE
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr622:
		// line internal/php8/scanner.rl:266
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.setTokenPosition(tkn)
			tok = token.T_NAMESPACE
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr624:
		// line internal/php8/scanner.rl:217
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.setTokenPosition(tkn)
			tok = token.T_NAME_RELATIVE
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr637:
		// line internal/php8/scanner.rl:267
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.setTokenPosition(tkn)
			tok = token.T_PRIVATE
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr645:
		// line internal/php8/scanner.rl:270
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.setTokenPosition(tkn)
			tok = token.T_PROTECTED
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr651:
		// line internal/php8/scanner.rl:268
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.setTokenPosition(tkn)
			tok = token.T_PUBLIC
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr666:
		// line internal/php8/scanner.rl:290
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.setTokenPosition(tkn)
			tok = token.T_REQUIRE
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr712:
		// line internal/php8/scanner.rl:287
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.setTokenPosition(tkn)
			tok = token.T_YIELD
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr713:
		// line internal/php8/scanner.rl:220
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.setTokenPosition(tkn)
			tok = token.T_NS_SEPARATOR
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr714:
		// line internal/php8/scanner.rl:219
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.setTokenPosition(tkn)
			tok = token.T_NAME_FULLY_QUALIFIED
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr716:
		// line internal/php8/scanner.rl:317
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_XOR_EQUAL
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr790:
		// line internal/php8/scanner.rl:310
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_OR_EQUAL
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	tr791:
		// line internal/php8/scanner.rl:308
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_BOOLEAN_OR
			{
				(lex.p)++
				lex.cs = 167
				goto _out
			}
		}
		goto st167
	st167:
		// line NONE:1
		lex.ts = 0

		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof167
		}
	st_case_167:
		// line NONE:1
		lex.ts = (lex.p)

		// line internal/php8/scanner.go:4037
		switch lex.data[(lex.p)] {
		case 10:
			goto tr11
		case 13:
			goto tr264
		case 32:
			goto tr263
		case 33:
			goto st171
		case 34:
			goto tr266
		case 35:
			goto st174
		case 36:
			goto st179
		case 37:
			goto st181
		case 38:
			goto st182
		case 39:
			goto tr271
		case 40:
			goto tr272
		case 42:
			goto st189
		case 43:
			goto st191
		case 45:
			goto st192
		case 46:
			goto tr277
		case 47:
			goto tr278
		case 48:
			goto tr279
		case 58:
			goto st203
		case 59:
			goto tr281
		case 60:
			goto st207
		case 61:
			goto st211
		case 62:
			goto st213
		case 63:
			goto tr285
		case 64:
			goto tr273
		case 65:
			goto tr286
		case 66:
			goto tr287
		case 67:
			goto tr288
		case 68:
			goto tr289
		case 69:
			goto tr290
		case 70:
			goto tr291
		case 71:
			goto tr292
		case 73:
			goto tr294
		case 76:
			goto tr295
		case 77:
			goto tr296
		case 78:
			goto tr297
		case 79:
			goto tr298
		case 80:
			goto tr299
		case 82:
			goto tr300
		case 83:
			goto tr301
		case 84:
			goto tr302
		case 85:
			goto tr303
		case 86:
			goto tr304
		case 87:
			goto tr305
		case 88:
			goto tr306
		case 89:
			goto tr307
		case 92:
			goto st471
		case 94:
			goto st473
		case 95:
			goto tr310
		case 96:
			goto tr311
		case 97:
			goto tr286
		case 98:
			goto tr287
		case 99:
			goto tr288
		case 100:
			goto tr289
		case 101:
			goto tr290
		case 102:
			goto tr291
		case 103:
			goto tr292
		case 105:
			goto tr294
		case 108:
			goto tr295
		case 109:
			goto tr296
		case 110:
			goto tr297
		case 111:
			goto tr298
		case 112:
			goto tr299
		case 114:
			goto tr300
		case 115:
			goto tr301
		case 116:
			goto tr302
		case 117:
			goto tr303
		case 118:
			goto tr304
		case 119:
			goto tr305
		case 120:
			goto tr306
		case 121:
			goto tr307
		case 123:
			goto tr312
		case 124:
			goto st539
		case 125:
			goto tr314
		case 126:
			goto tr273
		case 127:
			goto tr262
		}
		switch {
		case lex.data[(lex.p)] < 14:
			switch {
			case lex.data[(lex.p)] > 8:
				if 9 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 12 {
					goto tr263
				}
			default:
				goto tr262
			}
		case lex.data[(lex.p)] > 31:
			switch {
			case lex.data[(lex.p)] < 49:
				if 41 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 44 {
					goto tr273
				}
			case lex.data[(lex.p)] > 57:
				if 91 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 93 {
					goto tr273
				}
			default:
				goto tr110
			}
		default:
			goto tr262
		}
		goto tr293
	tr318:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:54

		goto st168
	tr263:
		// line NONE:1
		lex.te = (lex.p) + 1

		goto st168
	st168:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof168
		}
	st_case_168:
		// line internal/php8/scanner.go:4234
		switch lex.data[(lex.p)] {
		case 10:
			goto tr11
		case 13:
			goto tr316
		case 32:
			goto tr263
		}
		if 9 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 12 {
			goto tr263
		}
		goto tr315
	tr11:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st169
	tr319:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st169
	st169:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof169
		}
	st_case_169:
		// line internal/php8/scanner.go:4284
		switch lex.data[(lex.p)] {
		case 10:
			goto tr319
		case 13:
			goto tr320
		case 32:
			goto tr318
		}
		if 9 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 12 {
			goto tr318
		}
		goto tr317
	tr316:
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st6
	tr320:
		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st6
	st6:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof6
		}
	st_case_6:
		// line internal/php8/scanner.go:4328
		if lex.data[(lex.p)] == 10 {
			goto tr11
		}
		goto tr10
	tr264:
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st170
	st170:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof170
		}
	st_case_170:
		// line internal/php8/scanner.go:4350
		if lex.data[(lex.p)] == 10 {
			goto tr11
		}
		goto tr321
	st171:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof171
		}
	st_case_171:
		if lex.data[(lex.p)] == 61 {
			goto st172
		}
		goto tr322
	st172:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof172
		}
	st_case_172:
		if lex.data[(lex.p)] == 61 {
			goto tr325
		}
		goto tr324
	tr266:
		// line NONE:1
		lex.te = (lex.p) + 1

		goto st173
	st173:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof173
		}
	st_case_173:
		// line internal/php8/scanner.go:4383
		switch lex.data[(lex.p)] {
		case 10:
			goto tr14
		case 13:
			goto tr14
		case 34:
			goto tr15
		case 36:
			goto st8
		case 92:
			goto st9
		case 123:
			goto st10
		}
		goto st7
	tr14:
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st7
	st7:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof7
		}
	st_case_7:
		// line internal/php8/scanner.go:4416
		switch lex.data[(lex.p)] {
		case 10:
			goto tr14
		case 13:
			goto tr14
		case 34:
			goto tr15
		case 36:
			goto st8
		case 92:
			goto st9
		case 123:
			goto st10
		}
		goto st7
	st8:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof8
		}
	st_case_8:
		switch lex.data[(lex.p)] {
		case 10:
			goto tr14
		case 13:
			goto tr14
		case 34:
			goto tr15
		case 36:
			goto st8
		case 92:
			goto st9
		case 96:
			goto st7
		}
		switch {
		case lex.data[(lex.p)] < 91:
			if lex.data[(lex.p)] <= 64 {
				goto st7
			}
		case lex.data[(lex.p)] > 94:
			if 124 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
				goto st7
			}
		default:
			goto st7
		}
		goto tr12
	st9:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof9
		}
	st_case_9:
		switch lex.data[(lex.p)] {
		case 10:
			goto tr14
		case 13:
			goto tr14
		}
		goto st7
	st10:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof10
		}
	st_case_10:
		switch lex.data[(lex.p)] {
		case 10:
			goto tr14
		case 13:
			goto tr14
		case 34:
			goto tr15
		case 36:
			goto tr12
		case 92:
			goto st9
		}
		goto st7
	st174:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof174
		}
	st_case_174:
		_widec = int16(lex.data[(lex.p)])
		switch {
		case lex.data[(lex.p)] > 10:
			if 13 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 13 {
				_widec = 256 + (int16(lex.data[(lex.p)]) - 0)
				if lex.isNotPhpCloseToken() && lex.isNotNewLine() {
					_widec += 256
				}
			}
		case lex.data[(lex.p)] >= 10:
			_widec = 256 + (int16(lex.data[(lex.p)]) - 0)
			if lex.isNotPhpCloseToken() && lex.isNotNewLine() {
				_widec += 256
			}
		}
		switch _widec {
		case 91:
			goto tr329
		case 266:
			goto st175
		case 269:
			goto st175
		case 522:
			goto tr330
		case 525:
			goto tr331
		}
		switch {
		case _widec < 11:
			if _widec <= 9 {
				goto st175
			}
		case _widec > 12:
			if 14 <= _widec {
				goto st175
			}
		default:
			goto st175
		}
		goto tr327
	tr334:
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st175
	tr336:
		// line internal/php8/scanner.rl:54

		goto st175
	tr338:
		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st175
	st175:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof175
		}
	st_case_175:
		// line internal/php8/scanner.go:4574
		_widec = int16(lex.data[(lex.p)])
		switch {
		case lex.data[(lex.p)] < 11:
			switch {
			case lex.data[(lex.p)] > 9:
				if 10 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 10 {
					_widec = 256 + (int16(lex.data[(lex.p)]) - 0)
					if lex.isNotPhpCloseToken() && lex.isNotNewLine() {
						_widec += 256
					}
				}
			default:
				_widec = 256 + (int16(lex.data[(lex.p)]) - 0)
				if lex.isNotPhpCloseToken() && lex.isNotNewLine() {
					_widec += 256
				}
			}
		case lex.data[(lex.p)] > 12:
			switch {
			case lex.data[(lex.p)] > 13:
				if 14 <= lex.data[(lex.p)] {
					_widec = 256 + (int16(lex.data[(lex.p)]) - 0)
					if lex.isNotPhpCloseToken() && lex.isNotNewLine() {
						_widec += 256
					}
				}
			case lex.data[(lex.p)] >= 13:
				_widec = 256 + (int16(lex.data[(lex.p)]) - 0)
				if lex.isNotPhpCloseToken() && lex.isNotNewLine() {
					_widec += 256
				}
			}
		default:
			_widec = 256 + (int16(lex.data[(lex.p)]) - 0)
			if lex.isNotPhpCloseToken() && lex.isNotNewLine() {
				_widec += 256
			}
		}
		switch _widec {
		case 522:
			goto tr333
		case 525:
			goto tr334
		}
		if 512 <= _widec && _widec <= 767 {
			goto st175
		}
		goto tr332
	tr333:
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st176
	tr337:
		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st176
	st176:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof176
		}
	st_case_176:
		// line internal/php8/scanner.go:4654
		_widec = int16(lex.data[(lex.p)])
		switch {
		case lex.data[(lex.p)] < 11:
			switch {
			case lex.data[(lex.p)] > 9:
				if 10 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 10 {
					_widec = 256 + (int16(lex.data[(lex.p)]) - 0)
					if lex.isNotPhpCloseToken() && lex.isNotNewLine() {
						_widec += 256
					}
				}
			default:
				_widec = 256 + (int16(lex.data[(lex.p)]) - 0)
				if lex.isNotPhpCloseToken() && lex.isNotNewLine() {
					_widec += 256
				}
			}
		case lex.data[(lex.p)] > 12:
			switch {
			case lex.data[(lex.p)] > 13:
				if 14 <= lex.data[(lex.p)] {
					_widec = 256 + (int16(lex.data[(lex.p)]) - 0)
					if lex.isNotPhpCloseToken() && lex.isNotNewLine() {
						_widec += 256
					}
				}
			case lex.data[(lex.p)] >= 13:
				_widec = 256 + (int16(lex.data[(lex.p)]) - 0)
				if lex.isNotPhpCloseToken() && lex.isNotNewLine() {
					_widec += 256
				}
			}
		default:
			_widec = 256 + (int16(lex.data[(lex.p)]) - 0)
			if lex.isNotPhpCloseToken() && lex.isNotNewLine() {
				_widec += 256
			}
		}
		switch _widec {
		case 522:
			goto tr337
		case 525:
			goto tr338
		}
		if 512 <= _widec && _widec <= 767 {
			goto tr336
		}
		goto tr335
	tr330:
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st177
	st177:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof177
		}
	st_case_177:
		// line internal/php8/scanner.go:4720
		_widec = int16(lex.data[(lex.p)])
		switch {
		case lex.data[(lex.p)] < 11:
			switch {
			case lex.data[(lex.p)] > 9:
				if 10 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 10 {
					_widec = 256 + (int16(lex.data[(lex.p)]) - 0)
					if lex.isNotPhpCloseToken() && lex.isNotNewLine() {
						_widec += 256
					}
				}
			default:
				_widec = 256 + (int16(lex.data[(lex.p)]) - 0)
				if lex.isNotPhpCloseToken() && lex.isNotNewLine() {
					_widec += 256
				}
			}
		case lex.data[(lex.p)] > 12:
			switch {
			case lex.data[(lex.p)] > 13:
				if 14 <= lex.data[(lex.p)] {
					_widec = 256 + (int16(lex.data[(lex.p)]) - 0)
					if lex.isNotPhpCloseToken() && lex.isNotNewLine() {
						_widec += 256
					}
				}
			case lex.data[(lex.p)] >= 13:
				_widec = 256 + (int16(lex.data[(lex.p)]) - 0)
				if lex.isNotPhpCloseToken() && lex.isNotNewLine() {
					_widec += 256
				}
			}
		default:
			_widec = 256 + (int16(lex.data[(lex.p)]) - 0)
			if lex.isNotPhpCloseToken() && lex.isNotNewLine() {
				_widec += 256
			}
		}
		switch _widec {
		case 522:
			goto tr337
		case 525:
			goto tr338
		}
		switch {
		case _widec > 255:
			if 512 <= _widec && _widec <= 767 {
				goto tr336
			}
		default:
			goto tr340
		}
		goto tr339
	tr331:
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st178
	st178:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof178
		}
	st_case_178:
		// line internal/php8/scanner.go:4791
		_widec = int16(lex.data[(lex.p)])
		switch {
		case lex.data[(lex.p)] < 11:
			switch {
			case lex.data[(lex.p)] > 9:
				if 10 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 10 {
					_widec = 256 + (int16(lex.data[(lex.p)]) - 0)
					if lex.isNotPhpCloseToken() && lex.isNotNewLine() {
						_widec += 256
					}
				}
			default:
				_widec = 256 + (int16(lex.data[(lex.p)]) - 0)
				if lex.isNotPhpCloseToken() && lex.isNotNewLine() {
					_widec += 256
				}
			}
		case lex.data[(lex.p)] > 12:
			switch {
			case lex.data[(lex.p)] > 13:
				if 14 <= lex.data[(lex.p)] {
					_widec = 256 + (int16(lex.data[(lex.p)]) - 0)
					if lex.isNotPhpCloseToken() && lex.isNotNewLine() {
						_widec += 256
					}
				}
			case lex.data[(lex.p)] >= 13:
				_widec = 256 + (int16(lex.data[(lex.p)]) - 0)
				if lex.isNotPhpCloseToken() && lex.isNotNewLine() {
					_widec += 256
				}
			}
		default:
			_widec = 256 + (int16(lex.data[(lex.p)]) - 0)
			if lex.isNotPhpCloseToken() && lex.isNotNewLine() {
				_widec += 256
			}
		}
		switch _widec {
		case 522:
			goto tr330
		case 525:
			goto tr334
		}
		if 512 <= _widec && _widec <= 767 {
			goto st175
		}
		goto tr332
	st179:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof179
		}
	st_case_179:
		if lex.data[(lex.p)] == 96 {
			goto tr322
		}
		switch {
		case lex.data[(lex.p)] < 91:
			if lex.data[(lex.p)] <= 64 {
				goto tr322
			}
		case lex.data[(lex.p)] > 94:
			if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
				goto tr322
			}
		default:
			goto tr322
		}
		goto st180
	st180:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof180
		}
	st_case_180:
		if lex.data[(lex.p)] == 96 {
			goto tr342
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr342
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr342
				}
			case lex.data[(lex.p)] >= 91:
				goto tr342
			}
		default:
			goto tr342
		}
		goto st180
	st181:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof181
		}
	st_case_181:
		if lex.data[(lex.p)] == 61 {
			goto tr343
		}
		goto tr322
	st182:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof182
		}
	st_case_182:
		switch lex.data[(lex.p)] {
		case 10:
			goto tr346
		case 13:
			goto tr347
		case 32:
			goto st183
		case 36:
			goto tr348
		case 38:
			goto tr349
		case 46:
			goto tr350
		case 61:
			goto tr351
		}
		if 9 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 12 {
			goto st183
		}
		goto tr344
	tr21:
		// line internal/php8/scanner.rl:54

		goto st183
	st183:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof183
		}
	st_case_183:
		// line internal/php8/scanner.go:4930
		switch lex.data[(lex.p)] {
		case 10:
			goto tr346
		case 13:
			goto tr347
		case 32:
			goto st183
		case 36:
			goto tr348
		case 46:
			goto tr350
		}
		if 9 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 12 {
			goto st183
		}
		goto tr344
	tr346:
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st184
	tr22:
		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st184
	st184:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof184
		}
	st_case_184:
		// line internal/php8/scanner.go:4978
		switch lex.data[(lex.p)] {
		case 10:
			goto tr22
		case 13:
			goto tr23
		case 32:
			goto tr21
		case 36:
			goto tr24
		case 46:
			goto tr25
		}
		if 9 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 12 {
			goto tr21
		}
		goto tr20
	tr347:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st185
	tr23:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st185
	st185:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof185
		}
	st_case_185:
		// line internal/php8/scanner.go:5032
		if lex.data[(lex.p)] == 10 {
			goto tr353
		}
		goto tr352
	tr353:
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st11
	st11:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof11
		}
	st_case_11:
		// line internal/php8/scanner.go:5054
		switch lex.data[(lex.p)] {
		case 10:
			goto tr22
		case 13:
			goto tr23
		case 32:
			goto tr21
		case 36:
			goto tr24
		case 46:
			goto tr25
		}
		if 9 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 12 {
			goto tr21
		}
		goto tr20
	tr25:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:54

		goto st186
	tr350:
		// line NONE:1
		lex.te = (lex.p) + 1

		goto st186
	st186:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof186
		}
	st_case_186:
		// line internal/php8/scanner.go:5088
		if lex.data[(lex.p)] == 46 {
			goto st12
		}
		goto tr352
	st12:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof12
		}
	st_case_12:
		if lex.data[(lex.p)] == 46 {
			goto tr26
		}
		goto tr19
	tr271:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:417
		lex.act = 161
		goto st187
	st187:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof187
		}
	st_case_187:
		// line internal/php8/scanner.go:5114
		switch lex.data[(lex.p)] {
		case 10:
			goto tr29
		case 13:
			goto tr29
		case 39:
			goto tr15
		case 92:
			goto st14
		}
		goto st13
	tr29:
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st13
	st13:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof13
		}
	st_case_13:
		// line internal/php8/scanner.go:5143
		switch lex.data[(lex.p)] {
		case 10:
			goto tr29
		case 13:
			goto tr29
		case 39:
			goto tr15
		case 92:
			goto st14
		}
		goto st13
	st14:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof14
		}
	st_case_14:
		switch lex.data[(lex.p)] {
		case 10:
			goto tr29
		case 13:
			goto tr29
		}
		goto st13
	tr272:
		// line NONE:1
		lex.te = (lex.p) + 1

		goto st188
	st188:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof188
		}
	st_case_188:
		// line internal/php8/scanner.go:5177
		switch lex.data[(lex.p)] {
		case 9:
			goto st15
		case 32:
			goto st15
		case 65:
			goto st16
		case 66:
			goto st21
		case 68:
			goto st33
		case 70:
			goto st39
		case 73:
			goto st43
		case 79:
			goto st50
		case 82:
			goto st56
		case 83:
			goto st60
		case 85:
			goto st65
		case 97:
			goto st16
		case 98:
			goto st21
		case 100:
			goto st33
		case 102:
			goto st39
		case 105:
			goto st43
		case 111:
			goto st50
		case 114:
			goto st56
		case 115:
			goto st60
		case 117:
			goto st65
		}
		if 11 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 12 {
			goto st15
		}
		goto tr322
	st15:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof15
		}
	st_case_15:
		switch lex.data[(lex.p)] {
		case 9:
			goto st15
		case 32:
			goto st15
		case 65:
			goto st16
		case 66:
			goto st21
		case 68:
			goto st33
		case 70:
			goto st39
		case 73:
			goto st43
		case 79:
			goto st50
		case 82:
			goto st56
		case 83:
			goto st60
		case 85:
			goto st65
		case 97:
			goto st16
		case 98:
			goto st21
		case 100:
			goto st33
		case 102:
			goto st39
		case 105:
			goto st43
		case 111:
			goto st50
		case 114:
			goto st56
		case 115:
			goto st60
		case 117:
			goto st65
		}
		if 11 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 12 {
			goto st15
		}
		goto tr31
	st16:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof16
		}
	st_case_16:
		switch lex.data[(lex.p)] {
		case 82:
			goto st17
		case 114:
			goto st17
		}
		goto tr31
	st17:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof17
		}
	st_case_17:
		switch lex.data[(lex.p)] {
		case 82:
			goto st18
		case 114:
			goto st18
		}
		goto tr31
	st18:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof18
		}
	st_case_18:
		switch lex.data[(lex.p)] {
		case 65:
			goto st19
		case 97:
			goto st19
		}
		goto tr31
	st19:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof19
		}
	st_case_19:
		switch lex.data[(lex.p)] {
		case 89:
			goto st20
		case 121:
			goto st20
		}
		goto tr31
	st20:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof20
		}
	st_case_20:
		switch lex.data[(lex.p)] {
		case 9:
			goto st20
		case 32:
			goto st20
		case 41:
			goto tr46
		}
		if 11 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 12 {
			goto st20
		}
		goto tr31
	st21:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof21
		}
	st_case_21:
		switch lex.data[(lex.p)] {
		case 73:
			goto st22
		case 79:
			goto st27
		case 105:
			goto st22
		case 111:
			goto st27
		}
		goto tr31
	st22:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof22
		}
	st_case_22:
		switch lex.data[(lex.p)] {
		case 78:
			goto st23
		case 110:
			goto st23
		}
		goto tr31
	st23:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof23
		}
	st_case_23:
		switch lex.data[(lex.p)] {
		case 65:
			goto st24
		case 97:
			goto st24
		}
		goto tr31
	st24:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof24
		}
	st_case_24:
		switch lex.data[(lex.p)] {
		case 82:
			goto st25
		case 114:
			goto st25
		}
		goto tr31
	st25:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof25
		}
	st_case_25:
		switch lex.data[(lex.p)] {
		case 89:
			goto st26
		case 121:
			goto st26
		}
		goto tr31
	st26:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof26
		}
	st_case_26:
		switch lex.data[(lex.p)] {
		case 9:
			goto st26
		case 32:
			goto st26
		case 41:
			goto tr53
		}
		if 11 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 12 {
			goto st26
		}
		goto tr31
	st27:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof27
		}
	st_case_27:
		switch lex.data[(lex.p)] {
		case 79:
			goto st28
		case 111:
			goto st28
		}
		goto tr31
	st28:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof28
		}
	st_case_28:
		switch lex.data[(lex.p)] {
		case 76:
			goto st29
		case 108:
			goto st29
		}
		goto tr31
	st29:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof29
		}
	st_case_29:
		switch lex.data[(lex.p)] {
		case 9:
			goto st30
		case 32:
			goto st30
		case 41:
			goto tr57
		case 69:
			goto st31
		case 101:
			goto st31
		}
		if 11 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 12 {
			goto st30
		}
		goto tr31
	st30:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof30
		}
	st_case_30:
		switch lex.data[(lex.p)] {
		case 9:
			goto st30
		case 32:
			goto st30
		case 41:
			goto tr57
		}
		if 11 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 12 {
			goto st30
		}
		goto tr31
	st31:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof31
		}
	st_case_31:
		switch lex.data[(lex.p)] {
		case 65:
			goto st32
		case 97:
			goto st32
		}
		goto tr31
	st32:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof32
		}
	st_case_32:
		switch lex.data[(lex.p)] {
		case 78:
			goto st30
		case 110:
			goto st30
		}
		goto tr31
	st33:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof33
		}
	st_case_33:
		switch lex.data[(lex.p)] {
		case 79:
			goto st34
		case 111:
			goto st34
		}
		goto tr31
	st34:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof34
		}
	st_case_34:
		switch lex.data[(lex.p)] {
		case 85:
			goto st35
		case 117:
			goto st35
		}
		goto tr31
	st35:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof35
		}
	st_case_35:
		switch lex.data[(lex.p)] {
		case 66:
			goto st36
		case 98:
			goto st36
		}
		goto tr31
	st36:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof36
		}
	st_case_36:
		switch lex.data[(lex.p)] {
		case 76:
			goto st37
		case 108:
			goto st37
		}
		goto tr31
	st37:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof37
		}
	st_case_37:
		switch lex.data[(lex.p)] {
		case 69:
			goto st38
		case 101:
			goto st38
		}
		goto tr31
	st38:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof38
		}
	st_case_38:
		switch lex.data[(lex.p)] {
		case 9:
			goto st38
		case 32:
			goto st38
		case 41:
			goto tr65
		}
		if 11 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 12 {
			goto st38
		}
		goto tr31
	st39:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof39
		}
	st_case_39:
		switch lex.data[(lex.p)] {
		case 76:
			goto st40
		case 108:
			goto st40
		}
		goto tr31
	st40:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof40
		}
	st_case_40:
		switch lex.data[(lex.p)] {
		case 79:
			goto st41
		case 111:
			goto st41
		}
		goto tr31
	st41:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof41
		}
	st_case_41:
		switch lex.data[(lex.p)] {
		case 65:
			goto st42
		case 97:
			goto st42
		}
		goto tr31
	st42:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof42
		}
	st_case_42:
		switch lex.data[(lex.p)] {
		case 84:
			goto st38
		case 116:
			goto st38
		}
		goto tr31
	st43:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof43
		}
	st_case_43:
		switch lex.data[(lex.p)] {
		case 78:
			goto st44
		case 110:
			goto st44
		}
		goto tr31
	st44:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof44
		}
	st_case_44:
		switch lex.data[(lex.p)] {
		case 84:
			goto st45
		case 116:
			goto st45
		}
		goto tr31
	st45:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof45
		}
	st_case_45:
		switch lex.data[(lex.p)] {
		case 9:
			goto st46
		case 32:
			goto st46
		case 41:
			goto tr72
		case 69:
			goto st47
		case 101:
			goto st47
		}
		if 11 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 12 {
			goto st46
		}
		goto tr31
	st46:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof46
		}
	st_case_46:
		switch lex.data[(lex.p)] {
		case 9:
			goto st46
		case 32:
			goto st46
		case 41:
			goto tr72
		}
		if 11 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 12 {
			goto st46
		}
		goto tr31
	st47:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof47
		}
	st_case_47:
		switch lex.data[(lex.p)] {
		case 71:
			goto st48
		case 103:
			goto st48
		}
		goto tr31
	st48:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof48
		}
	st_case_48:
		switch lex.data[(lex.p)] {
		case 69:
			goto st49
		case 101:
			goto st49
		}
		goto tr31
	st49:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof49
		}
	st_case_49:
		switch lex.data[(lex.p)] {
		case 82:
			goto st46
		case 114:
			goto st46
		}
		goto tr31
	st50:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof50
		}
	st_case_50:
		switch lex.data[(lex.p)] {
		case 66:
			goto st51
		case 98:
			goto st51
		}
		goto tr31
	st51:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof51
		}
	st_case_51:
		switch lex.data[(lex.p)] {
		case 74:
			goto st52
		case 106:
			goto st52
		}
		goto tr31
	st52:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof52
		}
	st_case_52:
		switch lex.data[(lex.p)] {
		case 69:
			goto st53
		case 101:
			goto st53
		}
		goto tr31
	st53:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof53
		}
	st_case_53:
		switch lex.data[(lex.p)] {
		case 67:
			goto st54
		case 99:
			goto st54
		}
		goto tr31
	st54:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof54
		}
	st_case_54:
		switch lex.data[(lex.p)] {
		case 84:
			goto st55
		case 116:
			goto st55
		}
		goto tr31
	st55:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof55
		}
	st_case_55:
		switch lex.data[(lex.p)] {
		case 9:
			goto st55
		case 32:
			goto st55
		case 41:
			goto tr81
		}
		if 11 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 12 {
			goto st55
		}
		goto tr31
	st56:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof56
		}
	st_case_56:
		switch lex.data[(lex.p)] {
		case 69:
			goto st57
		case 101:
			goto st57
		}
		goto tr31
	st57:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof57
		}
	st_case_57:
		switch lex.data[(lex.p)] {
		case 65:
			goto st58
		case 97:
			goto st58
		}
		goto tr31
	st58:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof58
		}
	st_case_58:
		switch lex.data[(lex.p)] {
		case 76:
			goto st59
		case 108:
			goto st59
		}
		goto tr31
	st59:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof59
		}
	st_case_59:
		switch lex.data[(lex.p)] {
		case 9:
			goto st59
		case 32:
			goto st59
		case 41:
			goto tr85
		}
		if 11 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 12 {
			goto st59
		}
		goto tr31
	st60:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof60
		}
	st_case_60:
		switch lex.data[(lex.p)] {
		case 84:
			goto st61
		case 116:
			goto st61
		}
		goto tr31
	st61:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof61
		}
	st_case_61:
		switch lex.data[(lex.p)] {
		case 82:
			goto st62
		case 114:
			goto st62
		}
		goto tr31
	st62:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof62
		}
	st_case_62:
		switch lex.data[(lex.p)] {
		case 73:
			goto st63
		case 105:
			goto st63
		}
		goto tr31
	st63:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof63
		}
	st_case_63:
		switch lex.data[(lex.p)] {
		case 78:
			goto st64
		case 110:
			goto st64
		}
		goto tr31
	st64:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof64
		}
	st_case_64:
		switch lex.data[(lex.p)] {
		case 71:
			goto st26
		case 103:
			goto st26
		}
		goto tr31
	st65:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof65
		}
	st_case_65:
		switch lex.data[(lex.p)] {
		case 78:
			goto st66
		case 110:
			goto st66
		}
		goto tr31
	st66:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof66
		}
	st_case_66:
		switch lex.data[(lex.p)] {
		case 83:
			goto st67
		case 115:
			goto st67
		}
		goto tr31
	st67:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof67
		}
	st_case_67:
		switch lex.data[(lex.p)] {
		case 69:
			goto st68
		case 101:
			goto st68
		}
		goto tr31
	st68:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof68
		}
	st_case_68:
		switch lex.data[(lex.p)] {
		case 84:
			goto st69
		case 116:
			goto st69
		}
		goto tr31
	st69:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof69
		}
	st_case_69:
		switch lex.data[(lex.p)] {
		case 9:
			goto st69
		case 32:
			goto st69
		case 41:
			goto tr94
		}
		if 11 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 12 {
			goto st69
		}
		goto tr31
	st189:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof189
		}
	st_case_189:
		switch lex.data[(lex.p)] {
		case 42:
			goto st190
		case 61:
			goto tr356
		}
		goto tr322
	st190:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof190
		}
	st_case_190:
		if lex.data[(lex.p)] == 61 {
			goto tr358
		}
		goto tr357
	st191:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof191
		}
	st_case_191:
		switch lex.data[(lex.p)] {
		case 43:
			goto tr359
		case 61:
			goto tr360
		}
		goto tr322
	st192:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof192
		}
	st_case_192:
		switch lex.data[(lex.p)] {
		case 45:
			goto tr361
		case 61:
			goto tr362
		case 62:
			goto tr363
		}
		goto tr322
	tr277:
		// line NONE:1
		lex.te = (lex.p) + 1

		goto st193
	st193:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof193
		}
	st_case_193:
		// line internal/php8/scanner.go:6042
		switch lex.data[(lex.p)] {
		case 46:
			goto st70
		case 61:
			goto tr365
		}
		if 48 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 57 {
			goto tr99
		}
		goto tr322
	st70:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof70
		}
	st_case_70:
		if lex.data[(lex.p)] == 46 {
			goto tr95
		}
		goto tr31
	tr99:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:170
		lex.act = 10
		goto st194
	st194:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof194
		}
	st_case_194:
		// line internal/php8/scanner.go:6074
		switch lex.data[(lex.p)] {
		case 69:
			goto st71
		case 95:
			goto st73
		case 101:
			goto st71
		}
		if 48 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 57 {
			goto tr99
		}
		goto tr366
	st71:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof71
		}
	st_case_71:
		switch lex.data[(lex.p)] {
		case 43:
			goto st72
		case 45:
			goto st72
		}
		if 48 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 57 {
			goto tr97
		}
		goto tr27
	st72:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof72
		}
	st_case_72:
		if 48 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 57 {
			goto tr97
		}
		goto tr27
	tr97:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:170
		lex.act = 10
		goto st195
	st195:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof195
		}
	st_case_195:
		// line internal/php8/scanner.go:6123
		if lex.data[(lex.p)] == 95 {
			goto st72
		}
		if 48 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 57 {
			goto tr97
		}
		goto tr366
	st73:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof73
		}
	st_case_73:
		if 48 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 57 {
			goto tr99
		}
		goto tr98
	tr278:
		// line NONE:1
		lex.te = (lex.p) + 1

		goto st196
	st196:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof196
		}
	st_case_196:
		// line internal/php8/scanner.go:6150
		switch lex.data[(lex.p)] {
		case 42:
			goto st74
		case 47:
			goto st175
		case 61:
			goto tr369
		}
		goto tr322
	tr102:
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st74
	tr104:
		// line internal/php8/scanner.rl:54

		goto st74
	tr106:
		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st74
	st74:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof74
		}
	st_case_74:
		// line internal/php8/scanner.go:6195
		switch lex.data[(lex.p)] {
		case 10:
			goto tr101
		case 13:
			goto tr102
		case 42:
			goto st76
		}
		goto st74
	tr101:
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st75
	tr105:
		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st75
	st75:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof75
		}
	st_case_75:
		// line internal/php8/scanner.go:6236
		switch lex.data[(lex.p)] {
		case 10:
			goto tr105
		case 13:
			goto tr106
		case 42:
			goto tr107
		}
		goto tr104
	tr107:
		// line internal/php8/scanner.rl:54

		goto st76
	st76:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof76
		}
	st_case_76:
		// line internal/php8/scanner.go:6255
		switch lex.data[(lex.p)] {
		case 10:
			goto tr101
		case 13:
			goto tr102
		case 42:
			goto st76
		case 47:
			goto tr108
		}
		goto st74
	tr279:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:181
		lex.act = 12
		goto st197
	st197:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof197
		}
	st_case_197:
		// line internal/php8/scanner.go:6279
		switch lex.data[(lex.p)] {
		case 46:
			goto tr371
		case 66:
			goto st78
		case 69:
			goto st71
		case 79:
			goto st79
		case 88:
			goto st80
		case 95:
			goto st77
		case 98:
			goto st78
		case 101:
			goto st71
		case 111:
			goto st79
		case 120:
			goto st80
		}
		if 48 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 57 {
			goto tr110
		}
		goto tr370
	tr371:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:170
		lex.act = 10
		goto st198
	st198:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof198
		}
	st_case_198:
		// line internal/php8/scanner.go:6318
		switch lex.data[(lex.p)] {
		case 69:
			goto st71
		case 101:
			goto st71
		}
		if 48 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 57 {
			goto tr99
		}
		goto tr366
	tr110:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:181
		lex.act = 12
		goto st199
	st199:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof199
		}
	st_case_199:
		// line internal/php8/scanner.go:6341
		switch lex.data[(lex.p)] {
		case 46:
			goto tr371
		case 69:
			goto st71
		case 95:
			goto st77
		case 101:
			goto st71
		}
		if 48 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 57 {
			goto tr110
		}
		goto tr370
	st77:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof77
		}
	st_case_77:
		if 48 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 57 {
			goto tr110
		}
		goto tr109
	st78:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof78
		}
	st_case_78:
		if 48 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 49 {
			goto tr111
		}
		goto tr27
	tr111:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:171
		lex.act = 11
		goto st200
	st200:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof200
		}
	st_case_200:
		// line internal/php8/scanner.go:6386
		if lex.data[(lex.p)] == 95 {
			goto st78
		}
		if 48 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 49 {
			goto tr111
		}
		goto tr376
	st79:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof79
		}
	st_case_79:
		if 48 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 55 {
			goto tr112
		}
		goto tr27
	tr112:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:206
		lex.act = 14
		goto st201
	st201:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof201
		}
	st_case_201:
		// line internal/php8/scanner.go:6415
		if lex.data[(lex.p)] == 95 {
			goto st79
		}
		if 48 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 55 {
			goto tr112
		}
		goto tr377
	st80:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof80
		}
	st_case_80:
		switch {
		case lex.data[(lex.p)] < 65:
			if 48 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 57 {
				goto tr113
			}
		case lex.data[(lex.p)] > 70:
			if 97 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 102 {
				goto tr113
			}
		default:
			goto tr113
		}
		goto tr27
	tr113:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:196
		lex.act = 13
		goto st202
	st202:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof202
		}
	st_case_202:
		// line internal/php8/scanner.go:6453
		if lex.data[(lex.p)] == 95 {
			goto st80
		}
		switch {
		case lex.data[(lex.p)] < 65:
			if 48 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 57 {
				goto tr113
			}
		case lex.data[(lex.p)] > 70:
			if 97 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 102 {
				goto tr113
			}
		default:
			goto tr113
		}
		goto tr378
	st203:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof203
		}
	st_case_203:
		if lex.data[(lex.p)] == 58 {
			goto tr379
		}
		goto tr322
	tr281:
		// line NONE:1
		lex.te = (lex.p) + 1

		goto st204
	st204:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof204
		}
	st_case_204:
		// line internal/php8/scanner.go:6489
		switch lex.data[(lex.p)] {
		case 10:
			goto tr115
		case 13:
			goto tr116
		case 32:
			goto st81
		case 63:
			goto st84
		}
		if 9 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 12 {
			goto st81
		}
		goto tr322
	tr118:
		// line internal/php8/scanner.rl:54

		goto st81
	st81:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof81
		}
	st_case_81:
		// line internal/php8/scanner.go:6513
		switch lex.data[(lex.p)] {
		case 10:
			goto tr115
		case 13:
			goto tr116
		case 32:
			goto st81
		case 63:
			goto st84
		}
		if 9 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 12 {
			goto st81
		}
		goto tr31
	tr115:
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st82
	tr119:
		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st82
	st82:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof82
		}
	st_case_82:
		// line internal/php8/scanner.go:6559
		switch lex.data[(lex.p)] {
		case 10:
			goto tr119
		case 13:
			goto tr120
		case 32:
			goto tr118
		case 63:
			goto tr121
		}
		if 9 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 12 {
			goto tr118
		}
		goto tr31
	tr116:
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st83
	tr120:
		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st83
	st83:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof83
		}
	st_case_83:
		// line internal/php8/scanner.go:6605
		if lex.data[(lex.p)] == 10 {
			goto tr115
		}
		goto tr31
	tr121:
		// line internal/php8/scanner.rl:54

		goto st84
	st84:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof84
		}
	st_case_84:
		// line internal/php8/scanner.go:6619
		if lex.data[(lex.p)] == 62 {
			goto tr122
		}
		goto tr31
	tr122:
		// line NONE:1
		lex.te = (lex.p) + 1

		goto st205
	st205:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof205
		}
	st_case_205:
		// line internal/php8/scanner.go:6634
		switch lex.data[(lex.p)] {
		case 10:
			goto tr124
		case 13:
			goto tr381
		}
		goto tr380
	tr124:
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st206
	st206:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof206
		}
	st_case_206:
		// line internal/php8/scanner.go:6659
		goto tr382
	tr381:
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st85
	st85:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof85
		}
	st_case_85:
		// line internal/php8/scanner.go:6678
		if lex.data[(lex.p)] == 10 {
			goto tr124
		}
		goto tr123
	st207:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof207
		}
	st_case_207:
		switch lex.data[(lex.p)] {
		case 60:
			goto tr383
		case 61:
			goto st210
		case 62:
			goto tr385
		}
		goto tr322
	tr383:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:332
		lex.act = 129
		goto st208
	st208:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof208
		}
	st_case_208:
		// line internal/php8/scanner.go:6709
		switch lex.data[(lex.p)] {
		case 60:
			goto st86
		case 61:
			goto tr387
		}
		goto tr386
	st86:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof86
		}
	st_case_86:
		switch lex.data[(lex.p)] {
		case 9:
			goto st86
		case 32:
			goto st86
		case 34:
			goto st87
		case 39:
			goto st91
		case 96:
			goto tr27
		}
		switch {
		case lex.data[(lex.p)] < 91:
			if lex.data[(lex.p)] <= 64 {
				goto tr27
			}
		case lex.data[(lex.p)] > 94:
			if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
				goto tr27
			}
		default:
			goto tr27
		}
		goto tr128
	st87:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof87
		}
	st_case_87:
		if lex.data[(lex.p)] == 96 {
			goto tr27
		}
		switch {
		case lex.data[(lex.p)] < 91:
			if lex.data[(lex.p)] <= 64 {
				goto tr27
			}
		case lex.data[(lex.p)] > 94:
			if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
				goto tr27
			}
		default:
			goto tr27
		}
		goto tr129
	tr129:
		// line internal/php8/scanner.rl:35
		lblStart = lex.p
		goto st88
	st88:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof88
		}
	st_case_88:
		// line internal/php8/scanner.go:6777
		switch lex.data[(lex.p)] {
		case 34:
			goto tr130
		case 96:
			goto tr27
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr27
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr27
				}
			case lex.data[(lex.p)] >= 91:
				goto tr27
			}
		default:
			goto tr27
		}
		goto st88
	tr130:
		// line internal/php8/scanner.rl:36
		lblEnd = lex.p
		goto st89
	st89:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof89
		}
	st_case_89:
		// line internal/php8/scanner.go:6811
		switch lex.data[(lex.p)] {
		case 10:
			goto tr132
		case 13:
			goto tr133
		}
		goto tr27
	tr132:
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st209
	tr136:
		// line internal/php8/scanner.rl:36
		lblEnd = lex.p
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st209
	st209:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof209
		}
	st_case_209:
		// line internal/php8/scanner.go:6850
		goto tr388
	tr133:
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st90
	tr137:
		// line internal/php8/scanner.rl:36
		lblEnd = lex.p
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st90
	st90:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof90
		}
	st_case_90:
		// line internal/php8/scanner.go:6883
		if lex.data[(lex.p)] == 10 {
			goto tr132
		}
		goto tr27
	st91:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof91
		}
	st_case_91:
		if lex.data[(lex.p)] == 96 {
			goto tr27
		}
		switch {
		case lex.data[(lex.p)] < 91:
			if lex.data[(lex.p)] <= 64 {
				goto tr27
			}
		case lex.data[(lex.p)] > 94:
			if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
				goto tr27
			}
		default:
			goto tr27
		}
		goto tr134
	tr134:
		// line internal/php8/scanner.rl:35
		lblStart = lex.p
		goto st92
	st92:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof92
		}
	st_case_92:
		// line internal/php8/scanner.go:6918
		switch lex.data[(lex.p)] {
		case 39:
			goto tr130
		case 96:
			goto tr27
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr27
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr27
				}
			case lex.data[(lex.p)] >= 91:
				goto tr27
			}
		default:
			goto tr27
		}
		goto st92
	tr128:
		// line internal/php8/scanner.rl:35
		lblStart = lex.p
		goto st93
	st93:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof93
		}
	st_case_93:
		// line internal/php8/scanner.go:6952
		switch lex.data[(lex.p)] {
		case 10:
			goto tr136
		case 13:
			goto tr137
		case 96:
			goto tr27
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr27
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr27
				}
			case lex.data[(lex.p)] >= 91:
				goto tr27
			}
		default:
			goto tr27
		}
		goto st93
	st210:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof210
		}
	st_case_210:
		if lex.data[(lex.p)] == 62 {
			goto tr390
		}
		goto tr389
	st211:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof211
		}
	st_case_211:
		switch lex.data[(lex.p)] {
		case 61:
			goto st212
		case 62:
			goto tr392
		}
		goto tr322
	st212:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof212
		}
	st_case_212:
		if lex.data[(lex.p)] == 61 {
			goto tr394
		}
		goto tr393
	st213:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof213
		}
	st_case_213:
		switch lex.data[(lex.p)] {
		case 61:
			goto tr395
		case 62:
			goto st214
		}
		goto tr322
	st214:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof214
		}
	st_case_214:
		if lex.data[(lex.p)] == 61 {
			goto tr398
		}
		goto tr397
	tr285:
		// line NONE:1
		lex.te = (lex.p) + 1

		goto st215
	st215:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof215
		}
	st_case_215:
		// line internal/php8/scanner.go:7040
		switch lex.data[(lex.p)] {
		case 45:
			goto st94
		case 62:
			goto tr400
		case 63:
			goto st218
		}
		goto tr322
	st94:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof94
		}
	st_case_94:
		if lex.data[(lex.p)] == 62 {
			goto tr139
		}
		goto tr31
	tr400:
		// line NONE:1
		lex.te = (lex.p) + 1

		goto st216
	st216:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof216
		}
	st_case_216:
		// line internal/php8/scanner.go:7069
		switch lex.data[(lex.p)] {
		case 10:
			goto tr141
		case 13:
			goto tr403
		}
		goto tr402
	tr141:
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st217
	st217:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof217
		}
	st_case_217:
		// line internal/php8/scanner.go:7094
		goto tr404
	tr403:
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st95
	st95:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof95
		}
	st_case_95:
		// line internal/php8/scanner.go:7113
		if lex.data[(lex.p)] == 10 {
			goto tr141
		}
		goto tr140
	st218:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof218
		}
	st_case_218:
		if lex.data[(lex.p)] == 61 {
			goto tr406
		}
		goto tr405
	tr286:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st219
	st219:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof219
		}
	st_case_219:
		// line internal/php8/scanner.go:7139
		switch lex.data[(lex.p)] {
		case 66:
			goto tr408
		case 78:
			goto tr409
		case 82:
			goto tr410
		case 83:
			goto tr411
		case 92:
			goto st96
		case 96:
			goto tr407
		case 98:
			goto tr408
		case 110:
			goto tr409
		case 114:
			goto tr410
		case 115:
			goto tr411
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr293:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st220
	tr411:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:224
		lex.act = 21
		goto st220
	tr419:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:222
		lex.act = 19
		goto st220
	tr420:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:302
		lex.act = 99
		goto st220
	tr423:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:223
		lex.act = 20
		goto st220
	tr428:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:225
		lex.act = 22
		goto st220
	tr440:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:226
		lex.act = 23
		goto st220
	tr441:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:227
		lex.act = 24
		goto st220
	tr443:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:228
		lex.act = 25
		goto st220
	tr450:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:255
		lex.act = 52
		goto st220
	tr454:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:229
		lex.act = 26
		goto st220
	tr456:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:230
		lex.act = 27
		goto st220
	tr460:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:231
		lex.act = 28
		goto st220
	tr464:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:232
		lex.act = 29
		goto st220
	tr467:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:235
		lex.act = 32
		goto st220
	tr473:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:233
		lex.act = 30
		goto st220
	tr477:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:234
		lex.act = 31
		goto st220
	tr478:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:249
		lex.act = 46
		goto st220
	tr486:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:236
		lex.act = 33
		goto st220
	tr491:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:238
		lex.act = 35
		goto st220
	tr494:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:239
		lex.act = 36
		goto st220
	tr507:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:240
		lex.act = 37
		goto st220
	tr514:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:242
		lex.act = 39
		goto st220
	tr515:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:243
		lex.act = 40
		goto st220
	tr520:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:244
		lex.act = 41
		goto st220
	tr524:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:245
		lex.act = 42
		goto st220
	tr530:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:248
		lex.act = 45
		goto st220
	tr536:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:250
		lex.act = 47
		goto st220
	tr538:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:256
		lex.act = 53
		goto st220
	tr545:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:252
		lex.act = 49
		goto st220
	tr551:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:254
		lex.act = 51
		goto st220
	tr557:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:257
		lex.act = 54
		goto st220
	tr559:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:258
		lex.act = 55
		goto st220
	tr560:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:259
		lex.act = 56
		goto st220
	tr571:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:261
		lex.act = 58
		goto st220
	tr584:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:289
		lex.act = 86
		goto st220
	tr592:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:262
		lex.act = 59
		goto st220
	tr596:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:263
		lex.act = 60
		goto st220
	tr602:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:264
		lex.act = 61
		goto st220
	tr605:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:260
		lex.act = 57
		goto st220
	tr608:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:265
		lex.act = 62
		goto st220
	tr612:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:278
		lex.act = 75
		goto st220
	tr625:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:301
		lex.act = 98
		goto st220
	tr626:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:303
		lex.act = 100
		goto st220
	tr633:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:269
		lex.act = 66
		goto st220
	tr661:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:275
		lex.act = 72
		goto st220
	tr671:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:291
		lex.act = 88
		goto st220
	tr674:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:274
		lex.act = 71
		goto st220
	tr680:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:276
		lex.act = 73
		goto st220
	tr684:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:277
		lex.act = 74
		goto st220
	tr689:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:279
		lex.act = 76
		goto st220
	tr691:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:281
		lex.act = 78
		goto st220
	tr693:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:280
		lex.act = 77
		goto st220
	tr698:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:282
		lex.act = 79
		goto st220
	tr699:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:283
		lex.act = 80
		goto st220
	tr701:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:284
		lex.act = 81
		goto st220
	tr705:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:285
		lex.act = 82
		goto st220
	tr707:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:304
		lex.act = 101
		goto st220
	tr731:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:292
		lex.act = 89
		goto st220
	tr735:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:293
		lex.act = 90
		goto st220
	tr741:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:294
		lex.act = 91
		goto st220
	tr749:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:295
		lex.act = 92
		goto st220
	tr761:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:300
		lex.act = 97
		goto st220
	tr766:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:296
		lex.act = 93
		goto st220
	tr773:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:298
		lex.act = 95
		goto st220
	tr783:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:297
		lex.act = 94
		goto st220
	tr789:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:299
		lex.act = 96
		goto st220
	st220:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof220
		}
	st_case_220:
		// line internal/php8/scanner.go:7654
		switch lex.data[(lex.p)] {
		case 92:
			goto st96
		case 96:
			goto tr27
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr27
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr27
				}
			case lex.data[(lex.p)] >= 91:
				goto tr27
			}
		default:
			goto tr27
		}
		goto tr293
	st96:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof96
		}
	st_case_96:
		if lex.data[(lex.p)] == 96 {
			goto tr27
		}
		switch {
		case lex.data[(lex.p)] < 91:
			if lex.data[(lex.p)] <= 64 {
				goto tr27
			}
		case lex.data[(lex.p)] > 94:
			if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
				goto tr27
			}
		default:
			goto tr27
		}
		goto tr142
	tr142:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:218
		lex.act = 16
		goto st221
	st221:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof221
		}
	st_case_221:
		// line internal/php8/scanner.go:7712
		switch lex.data[(lex.p)] {
		case 92:
			goto st96
		case 96:
			goto tr413
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr413
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr413
				}
			case lex.data[(lex.p)] >= 91:
				goto tr413
			}
		default:
			goto tr413
		}
		goto tr142
	tr408:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st222
	st222:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof222
		}
	st_case_222:
		// line internal/php8/scanner.go:7749
		switch lex.data[(lex.p)] {
		case 83:
			goto tr414
		case 92:
			goto st96
		case 96:
			goto tr407
		case 115:
			goto tr414
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr414:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st223
	st223:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof223
		}
	st_case_223:
		// line internal/php8/scanner.go:7790
		switch lex.data[(lex.p)] {
		case 84:
			goto tr415
		case 92:
			goto st96
		case 96:
			goto tr407
		case 116:
			goto tr415
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr415:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st224
	st224:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof224
		}
	st_case_224:
		// line internal/php8/scanner.go:7831
		switch lex.data[(lex.p)] {
		case 82:
			goto tr416
		case 92:
			goto st96
		case 96:
			goto tr407
		case 114:
			goto tr416
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr416:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st225
	st225:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof225
		}
	st_case_225:
		// line internal/php8/scanner.go:7872
		switch lex.data[(lex.p)] {
		case 65:
			goto tr417
		case 92:
			goto st96
		case 96:
			goto tr407
		case 97:
			goto tr417
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr417:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st226
	st226:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof226
		}
	st_case_226:
		// line internal/php8/scanner.go:7913
		switch lex.data[(lex.p)] {
		case 67:
			goto tr418
		case 92:
			goto st96
		case 96:
			goto tr407
		case 99:
			goto tr418
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr418:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st227
	st227:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof227
		}
	st_case_227:
		// line internal/php8/scanner.go:7954
		switch lex.data[(lex.p)] {
		case 84:
			goto tr419
		case 92:
			goto st96
		case 96:
			goto tr407
		case 116:
			goto tr419
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr409:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st228
	st228:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof228
		}
	st_case_228:
		// line internal/php8/scanner.go:7995
		switch lex.data[(lex.p)] {
		case 68:
			goto tr420
		case 92:
			goto st96
		case 96:
			goto tr407
		case 100:
			goto tr420
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr410:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st229
	st229:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof229
		}
	st_case_229:
		// line internal/php8/scanner.go:8036
		switch lex.data[(lex.p)] {
		case 82:
			goto tr421
		case 92:
			goto st96
		case 96:
			goto tr407
		case 114:
			goto tr421
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr421:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st230
	st230:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof230
		}
	st_case_230:
		// line internal/php8/scanner.go:8077
		switch lex.data[(lex.p)] {
		case 65:
			goto tr422
		case 92:
			goto st96
		case 96:
			goto tr407
		case 97:
			goto tr422
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr422:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st231
	st231:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof231
		}
	st_case_231:
		// line internal/php8/scanner.go:8118
		switch lex.data[(lex.p)] {
		case 89:
			goto tr423
		case 92:
			goto st96
		case 96:
			goto tr407
		case 121:
			goto tr423
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr287:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st232
	st232:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof232
		}
	st_case_232:
		// line internal/php8/scanner.go:8159
		switch lex.data[(lex.p)] {
		case 34:
			goto tr266
		case 39:
			goto st13
		case 60:
			goto st97
		case 82:
			goto tr425
		case 92:
			goto st96
		case 96:
			goto tr407
		case 114:
			goto tr425
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	st97:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof97
		}
	st_case_97:
		if lex.data[(lex.p)] == 60 {
			goto st98
		}
		goto tr143
	st98:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof98
		}
	st_case_98:
		if lex.data[(lex.p)] == 60 {
			goto st86
		}
		goto tr143
	tr425:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st233
	st233:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof233
		}
	st_case_233:
		// line internal/php8/scanner.go:8224
		switch lex.data[(lex.p)] {
		case 69:
			goto tr426
		case 92:
			goto st96
		case 96:
			goto tr407
		case 101:
			goto tr426
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr426:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st234
	st234:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof234
		}
	st_case_234:
		// line internal/php8/scanner.go:8265
		switch lex.data[(lex.p)] {
		case 65:
			goto tr427
		case 92:
			goto st96
		case 96:
			goto tr407
		case 97:
			goto tr427
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr427:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st235
	st235:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof235
		}
	st_case_235:
		// line internal/php8/scanner.go:8306
		switch lex.data[(lex.p)] {
		case 75:
			goto tr428
		case 92:
			goto st96
		case 96:
			goto tr407
		case 107:
			goto tr428
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr288:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st236
	st236:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof236
		}
	st_case_236:
		// line internal/php8/scanner.go:8347
		switch lex.data[(lex.p)] {
		case 65:
			goto tr429
		case 70:
			goto tr430
		case 76:
			goto tr431
		case 79:
			goto tr432
		case 92:
			goto st96
		case 96:
			goto tr407
		case 97:
			goto tr429
		case 102:
			goto tr430
		case 108:
			goto tr431
		case 111:
			goto tr432
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr429:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st237
	st237:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof237
		}
	st_case_237:
		// line internal/php8/scanner.go:8400
		switch lex.data[(lex.p)] {
		case 76:
			goto tr433
		case 83:
			goto tr434
		case 84:
			goto tr435
		case 92:
			goto st96
		case 96:
			goto tr407
		case 108:
			goto tr433
		case 115:
			goto tr434
		case 116:
			goto tr435
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr433:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st238
	st238:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof238
		}
	st_case_238:
		// line internal/php8/scanner.go:8449
		switch lex.data[(lex.p)] {
		case 76:
			goto tr436
		case 92:
			goto st96
		case 96:
			goto tr407
		case 108:
			goto tr436
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr436:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st239
	st239:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof239
		}
	st_case_239:
		// line internal/php8/scanner.go:8490
		switch lex.data[(lex.p)] {
		case 65:
			goto tr437
		case 92:
			goto st96
		case 96:
			goto tr407
		case 97:
			goto tr437
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr437:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st240
	st240:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof240
		}
	st_case_240:
		// line internal/php8/scanner.go:8531
		switch lex.data[(lex.p)] {
		case 66:
			goto tr438
		case 92:
			goto st96
		case 96:
			goto tr407
		case 98:
			goto tr438
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr438:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st241
	st241:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof241
		}
	st_case_241:
		// line internal/php8/scanner.go:8572
		switch lex.data[(lex.p)] {
		case 76:
			goto tr439
		case 92:
			goto st96
		case 96:
			goto tr407
		case 108:
			goto tr439
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr439:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st242
	st242:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof242
		}
	st_case_242:
		// line internal/php8/scanner.go:8613
		switch lex.data[(lex.p)] {
		case 69:
			goto tr440
		case 92:
			goto st96
		case 96:
			goto tr407
		case 101:
			goto tr440
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr434:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st243
	st243:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof243
		}
	st_case_243:
		// line internal/php8/scanner.go:8654
		switch lex.data[(lex.p)] {
		case 69:
			goto tr441
		case 92:
			goto st96
		case 96:
			goto tr407
		case 101:
			goto tr441
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr435:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st244
	st244:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof244
		}
	st_case_244:
		// line internal/php8/scanner.go:8695
		switch lex.data[(lex.p)] {
		case 67:
			goto tr442
		case 92:
			goto st96
		case 96:
			goto tr407
		case 99:
			goto tr442
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr442:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st245
	st245:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof245
		}
	st_case_245:
		// line internal/php8/scanner.go:8736
		switch lex.data[(lex.p)] {
		case 72:
			goto tr443
		case 92:
			goto st96
		case 96:
			goto tr407
		case 104:
			goto tr443
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr430:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st246
	st246:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof246
		}
	st_case_246:
		// line internal/php8/scanner.go:8777
		switch lex.data[(lex.p)] {
		case 85:
			goto tr444
		case 92:
			goto st96
		case 96:
			goto tr407
		case 117:
			goto tr444
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr444:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st247
	st247:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof247
		}
	st_case_247:
		// line internal/php8/scanner.go:8818
		switch lex.data[(lex.p)] {
		case 78:
			goto tr445
		case 92:
			goto st96
		case 96:
			goto tr407
		case 110:
			goto tr445
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr445:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st248
	st248:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof248
		}
	st_case_248:
		// line internal/php8/scanner.go:8859
		switch lex.data[(lex.p)] {
		case 67:
			goto tr446
		case 92:
			goto st96
		case 96:
			goto tr407
		case 99:
			goto tr446
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr446:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st249
	st249:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof249
		}
	st_case_249:
		// line internal/php8/scanner.go:8900
		switch lex.data[(lex.p)] {
		case 84:
			goto tr447
		case 92:
			goto st96
		case 96:
			goto tr407
		case 116:
			goto tr447
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr447:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st250
	st250:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof250
		}
	st_case_250:
		// line internal/php8/scanner.go:8941
		switch lex.data[(lex.p)] {
		case 73:
			goto tr448
		case 92:
			goto st96
		case 96:
			goto tr407
		case 105:
			goto tr448
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr448:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st251
	st251:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof251
		}
	st_case_251:
		// line internal/php8/scanner.go:8982
		switch lex.data[(lex.p)] {
		case 79:
			goto tr449
		case 92:
			goto st96
		case 96:
			goto tr407
		case 111:
			goto tr449
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr449:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st252
	st252:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof252
		}
	st_case_252:
		// line internal/php8/scanner.go:9023
		switch lex.data[(lex.p)] {
		case 78:
			goto tr450
		case 92:
			goto st96
		case 96:
			goto tr407
		case 110:
			goto tr450
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr431:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st253
	st253:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof253
		}
	st_case_253:
		// line internal/php8/scanner.go:9064
		switch lex.data[(lex.p)] {
		case 65:
			goto tr451
		case 79:
			goto tr452
		case 92:
			goto st96
		case 96:
			goto tr407
		case 97:
			goto tr451
		case 111:
			goto tr452
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr451:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st254
	st254:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof254
		}
	st_case_254:
		// line internal/php8/scanner.go:9109
		switch lex.data[(lex.p)] {
		case 83:
			goto tr453
		case 92:
			goto st96
		case 96:
			goto tr407
		case 115:
			goto tr453
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr453:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st255
	st255:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof255
		}
	st_case_255:
		// line internal/php8/scanner.go:9150
		switch lex.data[(lex.p)] {
		case 83:
			goto tr454
		case 92:
			goto st96
		case 96:
			goto tr407
		case 115:
			goto tr454
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr452:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st256
	st256:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof256
		}
	st_case_256:
		// line internal/php8/scanner.go:9191
		switch lex.data[(lex.p)] {
		case 78:
			goto tr455
		case 92:
			goto st96
		case 96:
			goto tr407
		case 110:
			goto tr455
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr455:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st257
	st257:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof257
		}
	st_case_257:
		// line internal/php8/scanner.go:9232
		switch lex.data[(lex.p)] {
		case 69:
			goto tr456
		case 92:
			goto st96
		case 96:
			goto tr407
		case 101:
			goto tr456
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr432:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st258
	st258:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof258
		}
	st_case_258:
		// line internal/php8/scanner.go:9273
		switch lex.data[(lex.p)] {
		case 78:
			goto tr457
		case 92:
			goto st96
		case 96:
			goto tr407
		case 110:
			goto tr457
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr457:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st259
	st259:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof259
		}
	st_case_259:
		// line internal/php8/scanner.go:9314
		switch lex.data[(lex.p)] {
		case 83:
			goto tr458
		case 84:
			goto tr459
		case 92:
			goto st96
		case 96:
			goto tr407
		case 115:
			goto tr458
		case 116:
			goto tr459
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr458:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st260
	st260:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof260
		}
	st_case_260:
		// line internal/php8/scanner.go:9359
		switch lex.data[(lex.p)] {
		case 84:
			goto tr460
		case 92:
			goto st96
		case 96:
			goto tr407
		case 116:
			goto tr460
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr459:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st261
	st261:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof261
		}
	st_case_261:
		// line internal/php8/scanner.go:9400
		switch lex.data[(lex.p)] {
		case 73:
			goto tr461
		case 92:
			goto st96
		case 96:
			goto tr407
		case 105:
			goto tr461
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr461:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st262
	st262:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof262
		}
	st_case_262:
		// line internal/php8/scanner.go:9441
		switch lex.data[(lex.p)] {
		case 78:
			goto tr462
		case 92:
			goto st96
		case 96:
			goto tr407
		case 110:
			goto tr462
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr462:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st263
	st263:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof263
		}
	st_case_263:
		// line internal/php8/scanner.go:9482
		switch lex.data[(lex.p)] {
		case 85:
			goto tr463
		case 92:
			goto st96
		case 96:
			goto tr407
		case 117:
			goto tr463
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr463:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st264
	st264:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof264
		}
	st_case_264:
		// line internal/php8/scanner.go:9523
		switch lex.data[(lex.p)] {
		case 69:
			goto tr464
		case 92:
			goto st96
		case 96:
			goto tr407
		case 101:
			goto tr464
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr289:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st265
	st265:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof265
		}
	st_case_265:
		// line internal/php8/scanner.go:9564
		switch lex.data[(lex.p)] {
		case 69:
			goto tr465
		case 73:
			goto tr466
		case 79:
			goto tr467
		case 92:
			goto st96
		case 96:
			goto tr407
		case 101:
			goto tr465
		case 105:
			goto tr466
		case 111:
			goto tr467
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr465:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st266
	st266:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof266
		}
	st_case_266:
		// line internal/php8/scanner.go:9613
		switch lex.data[(lex.p)] {
		case 67:
			goto tr468
		case 70:
			goto tr469
		case 92:
			goto st96
		case 96:
			goto tr407
		case 99:
			goto tr468
		case 102:
			goto tr469
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr468:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st267
	st267:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof267
		}
	st_case_267:
		// line internal/php8/scanner.go:9658
		switch lex.data[(lex.p)] {
		case 76:
			goto tr470
		case 92:
			goto st96
		case 96:
			goto tr407
		case 108:
			goto tr470
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr470:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st268
	st268:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof268
		}
	st_case_268:
		// line internal/php8/scanner.go:9699
		switch lex.data[(lex.p)] {
		case 65:
			goto tr471
		case 92:
			goto st96
		case 96:
			goto tr407
		case 97:
			goto tr471
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr471:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st269
	st269:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof269
		}
	st_case_269:
		// line internal/php8/scanner.go:9740
		switch lex.data[(lex.p)] {
		case 82:
			goto tr472
		case 92:
			goto st96
		case 96:
			goto tr407
		case 114:
			goto tr472
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr472:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st270
	st270:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof270
		}
	st_case_270:
		// line internal/php8/scanner.go:9781
		switch lex.data[(lex.p)] {
		case 69:
			goto tr473
		case 92:
			goto st96
		case 96:
			goto tr407
		case 101:
			goto tr473
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr469:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st271
	st271:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof271
		}
	st_case_271:
		// line internal/php8/scanner.go:9822
		switch lex.data[(lex.p)] {
		case 65:
			goto tr474
		case 92:
			goto st96
		case 96:
			goto tr407
		case 97:
			goto tr474
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr474:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st272
	st272:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof272
		}
	st_case_272:
		// line internal/php8/scanner.go:9863
		switch lex.data[(lex.p)] {
		case 85:
			goto tr475
		case 92:
			goto st96
		case 96:
			goto tr407
		case 117:
			goto tr475
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr475:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st273
	st273:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof273
		}
	st_case_273:
		// line internal/php8/scanner.go:9904
		switch lex.data[(lex.p)] {
		case 76:
			goto tr476
		case 92:
			goto st96
		case 96:
			goto tr407
		case 108:
			goto tr476
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr476:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st274
	st274:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof274
		}
	st_case_274:
		// line internal/php8/scanner.go:9945
		switch lex.data[(lex.p)] {
		case 84:
			goto tr477
		case 92:
			goto st96
		case 96:
			goto tr407
		case 116:
			goto tr477
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr466:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st275
	st275:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof275
		}
	st_case_275:
		// line internal/php8/scanner.go:9986
		switch lex.data[(lex.p)] {
		case 69:
			goto tr478
		case 92:
			goto st96
		case 96:
			goto tr407
		case 101:
			goto tr478
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr290:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st276
	st276:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof276
		}
	st_case_276:
		// line internal/php8/scanner.go:10027
		switch lex.data[(lex.p)] {
		case 67:
			goto tr479
		case 76:
			goto tr480
		case 77:
			goto tr481
		case 78:
			goto tr482
		case 86:
			goto tr483
		case 88:
			goto tr484
		case 92:
			goto st96
		case 96:
			goto tr407
		case 99:
			goto tr479
		case 108:
			goto tr480
		case 109:
			goto tr481
		case 110:
			goto tr482
		case 118:
			goto tr483
		case 120:
			goto tr484
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr479:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st277
	st277:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof277
		}
	st_case_277:
		// line internal/php8/scanner.go:10088
		switch lex.data[(lex.p)] {
		case 72:
			goto tr485
		case 92:
			goto st96
		case 96:
			goto tr407
		case 104:
			goto tr485
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr485:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st278
	st278:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof278
		}
	st_case_278:
		// line internal/php8/scanner.go:10129
		switch lex.data[(lex.p)] {
		case 79:
			goto tr486
		case 92:
			goto st96
		case 96:
			goto tr407
		case 111:
			goto tr486
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr480:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st279
	st279:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof279
		}
	st_case_279:
		// line internal/php8/scanner.go:10170
		switch lex.data[(lex.p)] {
		case 83:
			goto tr487
		case 92:
			goto st96
		case 96:
			goto tr407
		case 115:
			goto tr487
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr487:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st280
	st280:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof280
		}
	st_case_280:
		// line internal/php8/scanner.go:10211
		switch lex.data[(lex.p)] {
		case 69:
			goto tr488
		case 92:
			goto st96
		case 96:
			goto tr407
		case 101:
			goto tr488
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr488:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:237
		lex.act = 34
		goto st281
	st281:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof281
		}
	st_case_281:
		// line internal/php8/scanner.go:10252
		switch lex.data[(lex.p)] {
		case 73:
			goto tr490
		case 92:
			goto st96
		case 96:
			goto tr489
		case 105:
			goto tr490
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr489
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr489
				}
			case lex.data[(lex.p)] >= 91:
				goto tr489
			}
		default:
			goto tr489
		}
		goto tr293
	tr490:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st282
	st282:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof282
		}
	st_case_282:
		// line internal/php8/scanner.go:10293
		switch lex.data[(lex.p)] {
		case 70:
			goto tr491
		case 92:
			goto st96
		case 96:
			goto tr407
		case 102:
			goto tr491
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr481:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st283
	st283:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof283
		}
	st_case_283:
		// line internal/php8/scanner.go:10334
		switch lex.data[(lex.p)] {
		case 80:
			goto tr492
		case 92:
			goto st96
		case 96:
			goto tr407
		case 112:
			goto tr492
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr492:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st284
	st284:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof284
		}
	st_case_284:
		// line internal/php8/scanner.go:10375
		switch lex.data[(lex.p)] {
		case 84:
			goto tr493
		case 92:
			goto st96
		case 96:
			goto tr407
		case 116:
			goto tr493
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr493:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st285
	st285:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof285
		}
	st_case_285:
		// line internal/php8/scanner.go:10416
		switch lex.data[(lex.p)] {
		case 89:
			goto tr494
		case 92:
			goto st96
		case 96:
			goto tr407
		case 121:
			goto tr494
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr482:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st286
	st286:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof286
		}
	st_case_286:
		// line internal/php8/scanner.go:10457
		switch lex.data[(lex.p)] {
		case 68:
			goto tr495
		case 85:
			goto tr496
		case 92:
			goto st96
		case 96:
			goto tr407
		case 100:
			goto tr495
		case 117:
			goto tr496
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr495:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st287
	st287:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof287
		}
	st_case_287:
		// line internal/php8/scanner.go:10502
		switch lex.data[(lex.p)] {
		case 68:
			goto tr497
		case 70:
			goto tr498
		case 73:
			goto tr499
		case 83:
			goto tr500
		case 87:
			goto tr501
		case 92:
			goto st96
		case 96:
			goto tr407
		case 100:
			goto tr497
		case 102:
			goto tr498
		case 105:
			goto tr499
		case 115:
			goto tr500
		case 119:
			goto tr501
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr497:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st288
	st288:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof288
		}
	st_case_288:
		// line internal/php8/scanner.go:10559
		switch lex.data[(lex.p)] {
		case 69:
			goto tr502
		case 92:
			goto st96
		case 96:
			goto tr407
		case 101:
			goto tr502
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr502:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st289
	st289:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof289
		}
	st_case_289:
		// line internal/php8/scanner.go:10600
		switch lex.data[(lex.p)] {
		case 67:
			goto tr503
		case 92:
			goto st96
		case 96:
			goto tr407
		case 99:
			goto tr503
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr503:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st290
	st290:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof290
		}
	st_case_290:
		// line internal/php8/scanner.go:10641
		switch lex.data[(lex.p)] {
		case 76:
			goto tr504
		case 92:
			goto st96
		case 96:
			goto tr407
		case 108:
			goto tr504
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr504:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st291
	st291:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof291
		}
	st_case_291:
		// line internal/php8/scanner.go:10682
		switch lex.data[(lex.p)] {
		case 65:
			goto tr505
		case 92:
			goto st96
		case 96:
			goto tr407
		case 97:
			goto tr505
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr505:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st292
	st292:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof292
		}
	st_case_292:
		// line internal/php8/scanner.go:10723
		switch lex.data[(lex.p)] {
		case 82:
			goto tr506
		case 92:
			goto st96
		case 96:
			goto tr407
		case 114:
			goto tr506
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr506:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st293
	st293:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof293
		}
	st_case_293:
		// line internal/php8/scanner.go:10764
		switch lex.data[(lex.p)] {
		case 69:
			goto tr507
		case 92:
			goto st96
		case 96:
			goto tr407
		case 101:
			goto tr507
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr498:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st294
	st294:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof294
		}
	st_case_294:
		// line internal/php8/scanner.go:10805
		switch lex.data[(lex.p)] {
		case 79:
			goto tr508
		case 92:
			goto st96
		case 96:
			goto tr407
		case 111:
			goto tr508
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr508:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st295
	st295:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof295
		}
	st_case_295:
		// line internal/php8/scanner.go:10846
		switch lex.data[(lex.p)] {
		case 82:
			goto tr509
		case 92:
			goto st96
		case 96:
			goto tr407
		case 114:
			goto tr509
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr509:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:241
		lex.act = 38
		goto st296
	st296:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof296
		}
	st_case_296:
		// line internal/php8/scanner.go:10887
		switch lex.data[(lex.p)] {
		case 69:
			goto tr511
		case 92:
			goto st96
		case 96:
			goto tr510
		case 101:
			goto tr511
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr510
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr510
				}
			case lex.data[(lex.p)] >= 91:
				goto tr510
			}
		default:
			goto tr510
		}
		goto tr293
	tr511:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st297
	st297:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof297
		}
	st_case_297:
		// line internal/php8/scanner.go:10928
		switch lex.data[(lex.p)] {
		case 65:
			goto tr512
		case 92:
			goto st96
		case 96:
			goto tr407
		case 97:
			goto tr512
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr512:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st298
	st298:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof298
		}
	st_case_298:
		// line internal/php8/scanner.go:10969
		switch lex.data[(lex.p)] {
		case 67:
			goto tr513
		case 92:
			goto st96
		case 96:
			goto tr407
		case 99:
			goto tr513
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr513:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st299
	st299:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof299
		}
	st_case_299:
		// line internal/php8/scanner.go:11010
		switch lex.data[(lex.p)] {
		case 72:
			goto tr514
		case 92:
			goto st96
		case 96:
			goto tr407
		case 104:
			goto tr514
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr499:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st300
	st300:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof300
		}
	st_case_300:
		// line internal/php8/scanner.go:11051
		switch lex.data[(lex.p)] {
		case 70:
			goto tr515
		case 92:
			goto st96
		case 96:
			goto tr407
		case 102:
			goto tr515
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr500:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st301
	st301:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof301
		}
	st_case_301:
		// line internal/php8/scanner.go:11092
		switch lex.data[(lex.p)] {
		case 87:
			goto tr516
		case 92:
			goto st96
		case 96:
			goto tr407
		case 119:
			goto tr516
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr516:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st302
	st302:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof302
		}
	st_case_302:
		// line internal/php8/scanner.go:11133
		switch lex.data[(lex.p)] {
		case 73:
			goto tr517
		case 92:
			goto st96
		case 96:
			goto tr407
		case 105:
			goto tr517
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr517:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st303
	st303:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof303
		}
	st_case_303:
		// line internal/php8/scanner.go:11174
		switch lex.data[(lex.p)] {
		case 84:
			goto tr518
		case 92:
			goto st96
		case 96:
			goto tr407
		case 116:
			goto tr518
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr518:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st304
	st304:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof304
		}
	st_case_304:
		// line internal/php8/scanner.go:11215
		switch lex.data[(lex.p)] {
		case 67:
			goto tr519
		case 92:
			goto st96
		case 96:
			goto tr407
		case 99:
			goto tr519
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr519:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st305
	st305:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof305
		}
	st_case_305:
		// line internal/php8/scanner.go:11256
		switch lex.data[(lex.p)] {
		case 72:
			goto tr520
		case 92:
			goto st96
		case 96:
			goto tr407
		case 104:
			goto tr520
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr501:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st306
	st306:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof306
		}
	st_case_306:
		// line internal/php8/scanner.go:11297
		switch lex.data[(lex.p)] {
		case 72:
			goto tr521
		case 92:
			goto st96
		case 96:
			goto tr407
		case 104:
			goto tr521
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr521:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st307
	st307:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof307
		}
	st_case_307:
		// line internal/php8/scanner.go:11338
		switch lex.data[(lex.p)] {
		case 73:
			goto tr522
		case 92:
			goto st96
		case 96:
			goto tr407
		case 105:
			goto tr522
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr522:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st308
	st308:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof308
		}
	st_case_308:
		// line internal/php8/scanner.go:11379
		switch lex.data[(lex.p)] {
		case 76:
			goto tr523
		case 92:
			goto st96
		case 96:
			goto tr407
		case 108:
			goto tr523
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr523:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st309
	st309:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof309
		}
	st_case_309:
		// line internal/php8/scanner.go:11420
		switch lex.data[(lex.p)] {
		case 69:
			goto tr524
		case 92:
			goto st96
		case 96:
			goto tr407
		case 101:
			goto tr524
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr496:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st310
	st310:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof310
		}
	st_case_310:
		// line internal/php8/scanner.go:11461
		switch lex.data[(lex.p)] {
		case 77:
			goto tr525
		case 92:
			goto st96
		case 96:
			goto tr407
		case 109:
			goto tr525
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr525:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st311
	st311:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof311
		}
	st_case_311:
		// line internal/php8/scanner.go:11502
		switch lex.data[(lex.p)] {
		case 10:
			goto tr146
		case 13:
			goto tr147
		case 32:
			goto st99
		case 35:
			goto st101
		case 47:
			goto st103
		case 92:
			goto st96
		case 96:
			goto tr407
		}
		switch {
		case lex.data[(lex.p)] < 14:
			switch {
			case lex.data[(lex.p)] > 8:
				if 9 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 12 {
					goto st99
				}
			default:
				goto tr407
			}
		case lex.data[(lex.p)] > 46:
			switch {
			case lex.data[(lex.p)] < 91:
				if 58 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 64 {
					goto tr407
				}
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			default:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr147:
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st99
	tr153:
		// line internal/php8/scanner.rl:54

		goto st99
	tr155:
		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st99
	st99:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof99
		}
	st_case_99:
		// line internal/php8/scanner.go:11581
		switch lex.data[(lex.p)] {
		case 10:
			goto tr146
		case 13:
			goto tr147
		case 32:
			goto st99
		case 35:
			goto st101
		case 47:
			goto st103
		case 69:
			goto tr151
		case 73:
			goto tr152
		case 96:
			goto tr143
		case 101:
			goto tr151
		case 105:
			goto tr152
		}
		switch {
		case lex.data[(lex.p)] < 14:
			switch {
			case lex.data[(lex.p)] > 8:
				if 9 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 12 {
					goto st99
				}
			default:
				goto tr143
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr143
				}
			case lex.data[(lex.p)] >= 91:
				goto tr143
			}
		default:
			goto tr143
		}
		goto tr150
	tr146:
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st100
	tr154:
		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st100
	st100:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof100
		}
	st_case_100:
		// line internal/php8/scanner.go:11658
		switch lex.data[(lex.p)] {
		case 10:
			goto tr154
		case 13:
			goto tr155
		case 32:
			goto tr153
		case 35:
			goto tr156
		case 47:
			goto tr157
		case 69:
			goto tr159
		case 73:
			goto tr160
		case 96:
			goto tr143
		case 101:
			goto tr159
		case 105:
			goto tr160
		}
		switch {
		case lex.data[(lex.p)] < 14:
			switch {
			case lex.data[(lex.p)] > 8:
				if 9 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 12 {
					goto tr153
				}
			default:
				goto tr143
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr143
				}
			case lex.data[(lex.p)] >= 91:
				goto tr143
			}
		default:
			goto tr143
		}
		goto tr158
	tr156:
		// line internal/php8/scanner.rl:54

		goto st101
	st101:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof101
		}
	st_case_101:
		// line internal/php8/scanner.go:11713
		switch lex.data[(lex.p)] {
		case 10:
			goto st99
		case 13:
			goto st99
		case 91:
			goto tr143
		}
		goto st102
	st102:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof102
		}
	st_case_102:
		switch lex.data[(lex.p)] {
		case 10:
			goto st99
		case 13:
			goto st99
		}
		goto st102
	tr157:
		// line internal/php8/scanner.rl:54

		goto st103
	st103:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof103
		}
	st_case_103:
		// line internal/php8/scanner.go:11744
		switch lex.data[(lex.p)] {
		case 42:
			goto st104
		case 47:
			goto st102
		}
		goto tr143
	tr164:
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st104
	tr166:
		// line internal/php8/scanner.rl:54

		goto st104
	tr168:
		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st104
	st104:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof104
		}
	st_case_104:
		// line internal/php8/scanner.go:11787
		switch lex.data[(lex.p)] {
		case 10:
			goto tr163
		case 13:
			goto tr164
		case 42:
			goto st106
		}
		goto st104
	tr163:
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st105
	tr167:
		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st105
	st105:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof105
		}
	st_case_105:
		// line internal/php8/scanner.go:11828
		switch lex.data[(lex.p)] {
		case 10:
			goto tr167
		case 13:
			goto tr168
		case 42:
			goto tr169
		}
		goto tr166
	tr169:
		// line internal/php8/scanner.rl:54

		goto st106
	st106:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof106
		}
	st_case_106:
		// line internal/php8/scanner.go:11847
		switch lex.data[(lex.p)] {
		case 10:
			goto tr163
		case 13:
			goto tr164
		case 42:
			goto st106
		case 47:
			goto st99
		}
		goto st104
	tr159:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:54

		goto st312
	tr151:
		// line NONE:1
		lex.te = (lex.p) + 1

		goto st312
	st312:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof312
		}
	st_case_312:
		// line internal/php8/scanner.go:11876
		switch lex.data[(lex.p)] {
		case 88:
			goto st107
		case 120:
			goto st107
		}
		goto tr526
	st107:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof107
		}
	st_case_107:
		switch lex.data[(lex.p)] {
		case 84:
			goto st108
		case 116:
			goto st108
		}
		goto tr170
	st108:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof108
		}
	st_case_108:
		switch lex.data[(lex.p)] {
		case 69:
			goto st109
		case 101:
			goto st109
		}
		goto tr170
	st109:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof109
		}
	st_case_109:
		switch lex.data[(lex.p)] {
		case 78:
			goto st110
		case 110:
			goto st110
		}
		goto tr170
	st110:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof110
		}
	st_case_110:
		switch lex.data[(lex.p)] {
		case 68:
			goto st111
		case 100:
			goto st111
		}
		goto tr170
	st111:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof111
		}
	st_case_111:
		switch lex.data[(lex.p)] {
		case 83:
			goto tr175
		case 115:
			goto tr175
		}
		goto tr170
	tr160:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:54

		goto st313
	tr152:
		// line NONE:1
		lex.te = (lex.p) + 1

		goto st313
	st313:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof313
		}
	st_case_313:
		// line internal/php8/scanner.go:11961
		switch lex.data[(lex.p)] {
		case 77:
			goto st112
		case 109:
			goto st112
		}
		goto tr526
	st112:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof112
		}
	st_case_112:
		switch lex.data[(lex.p)] {
		case 80:
			goto st113
		case 112:
			goto st113
		}
		goto tr170
	st113:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof113
		}
	st_case_113:
		switch lex.data[(lex.p)] {
		case 76:
			goto st114
		case 108:
			goto st114
		}
		goto tr170
	st114:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof114
		}
	st_case_114:
		switch lex.data[(lex.p)] {
		case 69:
			goto st115
		case 101:
			goto st115
		}
		goto tr170
	st115:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof115
		}
	st_case_115:
		switch lex.data[(lex.p)] {
		case 77:
			goto st116
		case 109:
			goto st116
		}
		goto tr170
	st116:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof116
		}
	st_case_116:
		switch lex.data[(lex.p)] {
		case 69:
			goto st117
		case 101:
			goto st117
		}
		goto tr170
	st117:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof117
		}
	st_case_117:
		switch lex.data[(lex.p)] {
		case 78:
			goto st118
		case 110:
			goto st118
		}
		goto tr170
	st118:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof118
		}
	st_case_118:
		switch lex.data[(lex.p)] {
		case 84:
			goto st111
		case 116:
			goto st111
		}
		goto tr170
	tr483:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st314
	st314:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof314
		}
	st_case_314:
		// line internal/php8/scanner.go:12065
		switch lex.data[(lex.p)] {
		case 65:
			goto tr529
		case 92:
			goto st96
		case 96:
			goto tr407
		case 97:
			goto tr529
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr529:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st315
	st315:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof315
		}
	st_case_315:
		// line internal/php8/scanner.go:12106
		switch lex.data[(lex.p)] {
		case 76:
			goto tr530
		case 92:
			goto st96
		case 96:
			goto tr407
		case 108:
			goto tr530
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr484:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st316
	st316:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof316
		}
	st_case_316:
		// line internal/php8/scanner.go:12147
		switch lex.data[(lex.p)] {
		case 73:
			goto tr531
		case 84:
			goto tr532
		case 92:
			goto st96
		case 96:
			goto tr407
		case 105:
			goto tr531
		case 116:
			goto tr532
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr531:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st317
	st317:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof317
		}
	st_case_317:
		// line internal/php8/scanner.go:12192
		switch lex.data[(lex.p)] {
		case 84:
			goto tr478
		case 92:
			goto st96
		case 96:
			goto tr407
		case 116:
			goto tr478
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr532:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st318
	st318:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof318
		}
	st_case_318:
		// line internal/php8/scanner.go:12233
		switch lex.data[(lex.p)] {
		case 69:
			goto tr533
		case 92:
			goto st96
		case 96:
			goto tr407
		case 101:
			goto tr533
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr533:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st319
	st319:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof319
		}
	st_case_319:
		// line internal/php8/scanner.go:12274
		switch lex.data[(lex.p)] {
		case 78:
			goto tr534
		case 92:
			goto st96
		case 96:
			goto tr407
		case 110:
			goto tr534
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr534:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st320
	st320:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof320
		}
	st_case_320:
		// line internal/php8/scanner.go:12315
		switch lex.data[(lex.p)] {
		case 68:
			goto tr535
		case 92:
			goto st96
		case 96:
			goto tr407
		case 100:
			goto tr535
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr535:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st321
	st321:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof321
		}
	st_case_321:
		// line internal/php8/scanner.go:12356
		switch lex.data[(lex.p)] {
		case 83:
			goto tr536
		case 92:
			goto st96
		case 96:
			goto tr407
		case 115:
			goto tr536
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr291:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st322
	st322:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof322
		}
	st_case_322:
		// line internal/php8/scanner.go:12397
		switch lex.data[(lex.p)] {
		case 73:
			goto tr537
		case 78:
			goto tr538
		case 79:
			goto tr539
		case 85:
			goto tr444
		case 92:
			goto st96
		case 96:
			goto tr407
		case 105:
			goto tr537
		case 110:
			goto tr538
		case 111:
			goto tr539
		case 117:
			goto tr444
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr537:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st323
	st323:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof323
		}
	st_case_323:
		// line internal/php8/scanner.go:12450
		switch lex.data[(lex.p)] {
		case 78:
			goto tr540
		case 92:
			goto st96
		case 96:
			goto tr407
		case 110:
			goto tr540
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr540:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st324
	st324:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof324
		}
	st_case_324:
		// line internal/php8/scanner.go:12491
		switch lex.data[(lex.p)] {
		case 65:
			goto tr541
		case 92:
			goto st96
		case 96:
			goto tr407
		case 97:
			goto tr541
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr541:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st325
	st325:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof325
		}
	st_case_325:
		// line internal/php8/scanner.go:12532
		switch lex.data[(lex.p)] {
		case 76:
			goto tr542
		case 92:
			goto st96
		case 96:
			goto tr407
		case 108:
			goto tr542
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr542:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:251
		lex.act = 48
		goto st326
	st326:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof326
		}
	st_case_326:
		// line internal/php8/scanner.go:12573
		switch lex.data[(lex.p)] {
		case 76:
			goto tr544
		case 92:
			goto st96
		case 96:
			goto tr543
		case 108:
			goto tr544
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr543
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr543
				}
			case lex.data[(lex.p)] >= 91:
				goto tr543
			}
		default:
			goto tr543
		}
		goto tr293
	tr544:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st327
	st327:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof327
		}
	st_case_327:
		// line internal/php8/scanner.go:12614
		switch lex.data[(lex.p)] {
		case 89:
			goto tr545
		case 92:
			goto st96
		case 96:
			goto tr407
		case 121:
			goto tr545
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr539:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st328
	st328:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof328
		}
	st_case_328:
		// line internal/php8/scanner.go:12655
		switch lex.data[(lex.p)] {
		case 82:
			goto tr546
		case 92:
			goto st96
		case 96:
			goto tr407
		case 114:
			goto tr546
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr546:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:253
		lex.act = 50
		goto st329
	st329:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof329
		}
	st_case_329:
		// line internal/php8/scanner.go:12696
		switch lex.data[(lex.p)] {
		case 69:
			goto tr548
		case 92:
			goto st96
		case 96:
			goto tr547
		case 101:
			goto tr548
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr547
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr547
				}
			case lex.data[(lex.p)] >= 91:
				goto tr547
			}
		default:
			goto tr547
		}
		goto tr293
	tr548:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st330
	st330:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof330
		}
	st_case_330:
		// line internal/php8/scanner.go:12737
		switch lex.data[(lex.p)] {
		case 65:
			goto tr549
		case 92:
			goto st96
		case 96:
			goto tr407
		case 97:
			goto tr549
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr549:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st331
	st331:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof331
		}
	st_case_331:
		// line internal/php8/scanner.go:12778
		switch lex.data[(lex.p)] {
		case 67:
			goto tr550
		case 92:
			goto st96
		case 96:
			goto tr407
		case 99:
			goto tr550
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr550:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st332
	st332:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof332
		}
	st_case_332:
		// line internal/php8/scanner.go:12819
		switch lex.data[(lex.p)] {
		case 72:
			goto tr551
		case 92:
			goto st96
		case 96:
			goto tr407
		case 104:
			goto tr551
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr292:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st333
	st333:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof333
		}
	st_case_333:
		// line internal/php8/scanner.go:12860
		switch lex.data[(lex.p)] {
		case 76:
			goto tr552
		case 79:
			goto tr553
		case 92:
			goto st96
		case 96:
			goto tr407
		case 108:
			goto tr552
		case 111:
			goto tr553
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr552:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st334
	st334:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof334
		}
	st_case_334:
		// line internal/php8/scanner.go:12905
		switch lex.data[(lex.p)] {
		case 79:
			goto tr554
		case 92:
			goto st96
		case 96:
			goto tr407
		case 111:
			goto tr554
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr554:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st335
	st335:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof335
		}
	st_case_335:
		// line internal/php8/scanner.go:12946
		switch lex.data[(lex.p)] {
		case 66:
			goto tr555
		case 92:
			goto st96
		case 96:
			goto tr407
		case 98:
			goto tr555
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr555:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st336
	st336:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof336
		}
	st_case_336:
		// line internal/php8/scanner.go:12987
		switch lex.data[(lex.p)] {
		case 65:
			goto tr556
		case 92:
			goto st96
		case 96:
			goto tr407
		case 97:
			goto tr556
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr556:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st337
	st337:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof337
		}
	st_case_337:
		// line internal/php8/scanner.go:13028
		switch lex.data[(lex.p)] {
		case 76:
			goto tr557
		case 92:
			goto st96
		case 96:
			goto tr407
		case 108:
			goto tr557
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr553:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st338
	st338:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof338
		}
	st_case_338:
		// line internal/php8/scanner.go:13069
		switch lex.data[(lex.p)] {
		case 84:
			goto tr558
		case 92:
			goto st96
		case 96:
			goto tr407
		case 116:
			goto tr558
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr558:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st339
	st339:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof339
		}
	st_case_339:
		// line internal/php8/scanner.go:13110
		switch lex.data[(lex.p)] {
		case 79:
			goto tr559
		case 92:
			goto st96
		case 96:
			goto tr407
		case 111:
			goto tr559
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr294:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st340
	st340:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof340
		}
	st_case_340:
		// line internal/php8/scanner.go:13151
		switch lex.data[(lex.p)] {
		case 70:
			goto tr560
		case 77:
			goto tr561
		case 78:
			goto tr562
		case 83:
			goto tr563
		case 92:
			goto st96
		case 96:
			goto tr407
		case 102:
			goto tr560
		case 109:
			goto tr561
		case 110:
			goto tr562
		case 115:
			goto tr563
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr561:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st341
	st341:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof341
		}
	st_case_341:
		// line internal/php8/scanner.go:13204
		switch lex.data[(lex.p)] {
		case 80:
			goto tr564
		case 92:
			goto st96
		case 96:
			goto tr407
		case 112:
			goto tr564
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr564:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st342
	st342:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof342
		}
	st_case_342:
		// line internal/php8/scanner.go:13245
		switch lex.data[(lex.p)] {
		case 76:
			goto tr565
		case 92:
			goto st96
		case 96:
			goto tr407
		case 108:
			goto tr565
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr565:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st343
	st343:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof343
		}
	st_case_343:
		// line internal/php8/scanner.go:13286
		switch lex.data[(lex.p)] {
		case 69:
			goto tr566
		case 92:
			goto st96
		case 96:
			goto tr407
		case 101:
			goto tr566
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr566:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st344
	st344:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof344
		}
	st_case_344:
		// line internal/php8/scanner.go:13327
		switch lex.data[(lex.p)] {
		case 77:
			goto tr567
		case 92:
			goto st96
		case 96:
			goto tr407
		case 109:
			goto tr567
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr567:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st345
	st345:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof345
		}
	st_case_345:
		// line internal/php8/scanner.go:13368
		switch lex.data[(lex.p)] {
		case 69:
			goto tr568
		case 92:
			goto st96
		case 96:
			goto tr407
		case 101:
			goto tr568
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr568:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st346
	st346:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof346
		}
	st_case_346:
		// line internal/php8/scanner.go:13409
		switch lex.data[(lex.p)] {
		case 78:
			goto tr569
		case 92:
			goto st96
		case 96:
			goto tr407
		case 110:
			goto tr569
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr569:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st347
	st347:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof347
		}
	st_case_347:
		// line internal/php8/scanner.go:13450
		switch lex.data[(lex.p)] {
		case 84:
			goto tr570
		case 92:
			goto st96
		case 96:
			goto tr407
		case 116:
			goto tr570
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr570:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st348
	st348:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof348
		}
	st_case_348:
		// line internal/php8/scanner.go:13491
		switch lex.data[(lex.p)] {
		case 83:
			goto tr571
		case 92:
			goto st96
		case 96:
			goto tr407
		case 115:
			goto tr571
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr562:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st349
	st349:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof349
		}
	st_case_349:
		// line internal/php8/scanner.go:13532
		switch lex.data[(lex.p)] {
		case 67:
			goto tr572
		case 83:
			goto tr573
		case 84:
			goto tr574
		case 92:
			goto st96
		case 96:
			goto tr407
		case 99:
			goto tr572
		case 115:
			goto tr573
		case 116:
			goto tr574
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr572:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st350
	st350:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof350
		}
	st_case_350:
		// line internal/php8/scanner.go:13581
		switch lex.data[(lex.p)] {
		case 76:
			goto tr575
		case 92:
			goto st96
		case 96:
			goto tr407
		case 108:
			goto tr575
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr575:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st351
	st351:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof351
		}
	st_case_351:
		// line internal/php8/scanner.go:13622
		switch lex.data[(lex.p)] {
		case 85:
			goto tr576
		case 92:
			goto st96
		case 96:
			goto tr407
		case 117:
			goto tr576
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr576:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st352
	st352:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof352
		}
	st_case_352:
		// line internal/php8/scanner.go:13663
		switch lex.data[(lex.p)] {
		case 68:
			goto tr577
		case 92:
			goto st96
		case 96:
			goto tr407
		case 100:
			goto tr577
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr577:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st353
	st353:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof353
		}
	st_case_353:
		// line internal/php8/scanner.go:13704
		switch lex.data[(lex.p)] {
		case 69:
			goto tr578
		case 92:
			goto st96
		case 96:
			goto tr407
		case 101:
			goto tr578
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr578:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:288
		lex.act = 85
		goto st354
	st354:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof354
		}
	st_case_354:
		// line internal/php8/scanner.go:13745
		switch lex.data[(lex.p)] {
		case 92:
			goto st96
		case 95:
			goto tr580
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr579
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 96:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr579
				}
			case lex.data[(lex.p)] >= 91:
				goto tr579
			}
		default:
			goto tr579
		}
		goto tr293
	tr580:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st355
	st355:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof355
		}
	st_case_355:
		// line internal/php8/scanner.go:13782
		switch lex.data[(lex.p)] {
		case 79:
			goto tr581
		case 92:
			goto st96
		case 96:
			goto tr407
		case 111:
			goto tr581
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr581:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st356
	st356:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof356
		}
	st_case_356:
		// line internal/php8/scanner.go:13823
		switch lex.data[(lex.p)] {
		case 78:
			goto tr582
		case 92:
			goto st96
		case 96:
			goto tr407
		case 110:
			goto tr582
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr582:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st357
	st357:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof357
		}
	st_case_357:
		// line internal/php8/scanner.go:13864
		switch lex.data[(lex.p)] {
		case 67:
			goto tr583
		case 92:
			goto st96
		case 96:
			goto tr407
		case 99:
			goto tr583
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr583:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st358
	st358:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof358
		}
	st_case_358:
		// line internal/php8/scanner.go:13905
		switch lex.data[(lex.p)] {
		case 69:
			goto tr584
		case 92:
			goto st96
		case 96:
			goto tr407
		case 101:
			goto tr584
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr573:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st359
	st359:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof359
		}
	st_case_359:
		// line internal/php8/scanner.go:13946
		switch lex.data[(lex.p)] {
		case 84:
			goto tr585
		case 92:
			goto st96
		case 96:
			goto tr407
		case 116:
			goto tr585
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr585:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st360
	st360:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof360
		}
	st_case_360:
		// line internal/php8/scanner.go:13987
		switch lex.data[(lex.p)] {
		case 65:
			goto tr586
		case 69:
			goto tr587
		case 92:
			goto st96
		case 96:
			goto tr407
		case 97:
			goto tr586
		case 101:
			goto tr587
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr586:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st361
	st361:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof361
		}
	st_case_361:
		// line internal/php8/scanner.go:14032
		switch lex.data[(lex.p)] {
		case 78:
			goto tr588
		case 92:
			goto st96
		case 96:
			goto tr407
		case 110:
			goto tr588
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr588:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st362
	st362:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof362
		}
	st_case_362:
		// line internal/php8/scanner.go:14073
		switch lex.data[(lex.p)] {
		case 67:
			goto tr589
		case 92:
			goto st96
		case 96:
			goto tr407
		case 99:
			goto tr589
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr589:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st363
	st363:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof363
		}
	st_case_363:
		// line internal/php8/scanner.go:14114
		switch lex.data[(lex.p)] {
		case 69:
			goto tr590
		case 92:
			goto st96
		case 96:
			goto tr407
		case 101:
			goto tr590
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr590:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st364
	st364:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof364
		}
	st_case_364:
		// line internal/php8/scanner.go:14155
		switch lex.data[(lex.p)] {
		case 79:
			goto tr591
		case 92:
			goto st96
		case 96:
			goto tr407
		case 111:
			goto tr591
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr591:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st365
	st365:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof365
		}
	st_case_365:
		// line internal/php8/scanner.go:14196
		switch lex.data[(lex.p)] {
		case 70:
			goto tr592
		case 92:
			goto st96
		case 96:
			goto tr407
		case 102:
			goto tr592
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr587:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st366
	st366:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof366
		}
	st_case_366:
		// line internal/php8/scanner.go:14237
		switch lex.data[(lex.p)] {
		case 65:
			goto tr593
		case 92:
			goto st96
		case 96:
			goto tr407
		case 97:
			goto tr593
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr593:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st367
	st367:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof367
		}
	st_case_367:
		// line internal/php8/scanner.go:14278
		switch lex.data[(lex.p)] {
		case 68:
			goto tr594
		case 92:
			goto st96
		case 96:
			goto tr407
		case 100:
			goto tr594
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr594:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st368
	st368:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof368
		}
	st_case_368:
		// line internal/php8/scanner.go:14319
		switch lex.data[(lex.p)] {
		case 79:
			goto tr595
		case 92:
			goto st96
		case 96:
			goto tr407
		case 111:
			goto tr595
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr595:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st369
	st369:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof369
		}
	st_case_369:
		// line internal/php8/scanner.go:14360
		switch lex.data[(lex.p)] {
		case 70:
			goto tr596
		case 92:
			goto st96
		case 96:
			goto tr407
		case 102:
			goto tr596
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr574:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st370
	st370:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof370
		}
	st_case_370:
		// line internal/php8/scanner.go:14401
		switch lex.data[(lex.p)] {
		case 69:
			goto tr597
		case 92:
			goto st96
		case 96:
			goto tr407
		case 101:
			goto tr597
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr597:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st371
	st371:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof371
		}
	st_case_371:
		// line internal/php8/scanner.go:14442
		switch lex.data[(lex.p)] {
		case 82:
			goto tr598
		case 92:
			goto st96
		case 96:
			goto tr407
		case 114:
			goto tr598
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr598:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st372
	st372:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof372
		}
	st_case_372:
		// line internal/php8/scanner.go:14483
		switch lex.data[(lex.p)] {
		case 70:
			goto tr599
		case 92:
			goto st96
		case 96:
			goto tr407
		case 102:
			goto tr599
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr599:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st373
	st373:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof373
		}
	st_case_373:
		// line internal/php8/scanner.go:14524
		switch lex.data[(lex.p)] {
		case 65:
			goto tr600
		case 92:
			goto st96
		case 96:
			goto tr407
		case 97:
			goto tr600
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr600:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st374
	st374:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof374
		}
	st_case_374:
		// line internal/php8/scanner.go:14565
		switch lex.data[(lex.p)] {
		case 67:
			goto tr601
		case 92:
			goto st96
		case 96:
			goto tr407
		case 99:
			goto tr601
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr601:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st375
	st375:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof375
		}
	st_case_375:
		// line internal/php8/scanner.go:14606
		switch lex.data[(lex.p)] {
		case 69:
			goto tr602
		case 92:
			goto st96
		case 96:
			goto tr407
		case 101:
			goto tr602
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr563:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st376
	st376:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof376
		}
	st_case_376:
		// line internal/php8/scanner.go:14647
		switch lex.data[(lex.p)] {
		case 83:
			goto tr603
		case 92:
			goto st96
		case 96:
			goto tr407
		case 115:
			goto tr603
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr603:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st377
	st377:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof377
		}
	st_case_377:
		// line internal/php8/scanner.go:14688
		switch lex.data[(lex.p)] {
		case 69:
			goto tr604
		case 92:
			goto st96
		case 96:
			goto tr407
		case 101:
			goto tr604
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr604:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st378
	st378:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof378
		}
	st_case_378:
		// line internal/php8/scanner.go:14729
		switch lex.data[(lex.p)] {
		case 84:
			goto tr605
		case 92:
			goto st96
		case 96:
			goto tr407
		case 116:
			goto tr605
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr295:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st379
	st379:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof379
		}
	st_case_379:
		// line internal/php8/scanner.go:14770
		switch lex.data[(lex.p)] {
		case 73:
			goto tr606
		case 92:
			goto st96
		case 96:
			goto tr407
		case 105:
			goto tr606
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr606:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st380
	st380:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof380
		}
	st_case_380:
		// line internal/php8/scanner.go:14811
		switch lex.data[(lex.p)] {
		case 83:
			goto tr607
		case 92:
			goto st96
		case 96:
			goto tr407
		case 115:
			goto tr607
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr607:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st381
	st381:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof381
		}
	st_case_381:
		// line internal/php8/scanner.go:14852
		switch lex.data[(lex.p)] {
		case 84:
			goto tr608
		case 92:
			goto st96
		case 96:
			goto tr407
		case 116:
			goto tr608
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr296:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st382
	st382:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof382
		}
	st_case_382:
		// line internal/php8/scanner.go:14893
		switch lex.data[(lex.p)] {
		case 65:
			goto tr609
		case 92:
			goto st96
		case 96:
			goto tr407
		case 97:
			goto tr609
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr609:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st383
	st383:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof383
		}
	st_case_383:
		// line internal/php8/scanner.go:14934
		switch lex.data[(lex.p)] {
		case 84:
			goto tr610
		case 92:
			goto st96
		case 96:
			goto tr407
		case 116:
			goto tr610
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr610:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st384
	st384:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof384
		}
	st_case_384:
		// line internal/php8/scanner.go:14975
		switch lex.data[(lex.p)] {
		case 67:
			goto tr611
		case 92:
			goto st96
		case 96:
			goto tr407
		case 99:
			goto tr611
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr611:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st385
	st385:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof385
		}
	st_case_385:
		// line internal/php8/scanner.go:15016
		switch lex.data[(lex.p)] {
		case 72:
			goto tr612
		case 92:
			goto st96
		case 96:
			goto tr407
		case 104:
			goto tr612
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr297:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st386
	st386:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof386
		}
	st_case_386:
		// line internal/php8/scanner.go:15057
		switch lex.data[(lex.p)] {
		case 65:
			goto tr613
		case 69:
			goto tr614
		case 92:
			goto st96
		case 96:
			goto tr407
		case 97:
			goto tr613
		case 101:
			goto tr614
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr613:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st387
	st387:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof387
		}
	st_case_387:
		// line internal/php8/scanner.go:15102
		switch lex.data[(lex.p)] {
		case 77:
			goto tr615
		case 92:
			goto st96
		case 96:
			goto tr407
		case 109:
			goto tr615
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr615:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st388
	st388:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof388
		}
	st_case_388:
		// line internal/php8/scanner.go:15143
		switch lex.data[(lex.p)] {
		case 69:
			goto tr616
		case 92:
			goto st96
		case 96:
			goto tr407
		case 101:
			goto tr616
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr616:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st389
	st389:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof389
		}
	st_case_389:
		// line internal/php8/scanner.go:15184
		switch lex.data[(lex.p)] {
		case 83:
			goto tr617
		case 92:
			goto st96
		case 96:
			goto tr407
		case 115:
			goto tr617
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr617:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st390
	st390:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof390
		}
	st_case_390:
		// line internal/php8/scanner.go:15225
		switch lex.data[(lex.p)] {
		case 80:
			goto tr618
		case 92:
			goto st96
		case 96:
			goto tr407
		case 112:
			goto tr618
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr618:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st391
	st391:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof391
		}
	st_case_391:
		// line internal/php8/scanner.go:15266
		switch lex.data[(lex.p)] {
		case 65:
			goto tr619
		case 92:
			goto st96
		case 96:
			goto tr407
		case 97:
			goto tr619
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr619:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st392
	st392:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof392
		}
	st_case_392:
		// line internal/php8/scanner.go:15307
		switch lex.data[(lex.p)] {
		case 67:
			goto tr620
		case 92:
			goto st96
		case 96:
			goto tr407
		case 99:
			goto tr620
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr620:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st393
	st393:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof393
		}
	st_case_393:
		// line internal/php8/scanner.go:15348
		switch lex.data[(lex.p)] {
		case 69:
			goto tr621
		case 92:
			goto st96
		case 96:
			goto tr407
		case 101:
			goto tr621
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr621:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:266
		lex.act = 63
		goto st394
	st394:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof394
		}
	st_case_394:
		// line internal/php8/scanner.go:15389
		switch lex.data[(lex.p)] {
		case 92:
			goto st119
		case 96:
			goto tr622
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr622
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr622
				}
			case lex.data[(lex.p)] >= 91:
				goto tr622
			}
		default:
			goto tr622
		}
		goto tr293
	st119:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof119
		}
	st_case_119:
		if lex.data[(lex.p)] == 96 {
			goto tr27
		}
		switch {
		case lex.data[(lex.p)] < 91:
			if lex.data[(lex.p)] <= 64 {
				goto tr27
			}
		case lex.data[(lex.p)] > 94:
			if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
				goto tr27
			}
		default:
			goto tr27
		}
		goto tr182
	tr182:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:217
		lex.act = 15
		goto st395
	st395:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof395
		}
	st_case_395:
		// line internal/php8/scanner.go:15447
		switch lex.data[(lex.p)] {
		case 92:
			goto st119
		case 96:
			goto tr624
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr624
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr624
				}
			case lex.data[(lex.p)] >= 91:
				goto tr624
			}
		default:
			goto tr624
		}
		goto tr182
	tr614:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st396
	st396:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof396
		}
	st_case_396:
		// line internal/php8/scanner.go:15484
		switch lex.data[(lex.p)] {
		case 87:
			goto tr625
		case 92:
			goto st96
		case 96:
			goto tr407
		case 119:
			goto tr625
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr298:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st397
	st397:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof397
		}
	st_case_397:
		// line internal/php8/scanner.go:15525
		switch lex.data[(lex.p)] {
		case 82:
			goto tr626
		case 92:
			goto st96
		case 96:
			goto tr407
		case 114:
			goto tr626
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr299:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st398
	st398:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof398
		}
	st_case_398:
		// line internal/php8/scanner.go:15566
		switch lex.data[(lex.p)] {
		case 82:
			goto tr627
		case 85:
			goto tr628
		case 92:
			goto st96
		case 96:
			goto tr407
		case 114:
			goto tr627
		case 117:
			goto tr628
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr627:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st399
	st399:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof399
		}
	st_case_399:
		// line internal/php8/scanner.go:15611
		switch lex.data[(lex.p)] {
		case 73:
			goto tr629
		case 79:
			goto tr630
		case 92:
			goto st96
		case 96:
			goto tr407
		case 105:
			goto tr629
		case 111:
			goto tr630
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr629:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st400
	st400:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof400
		}
	st_case_400:
		// line internal/php8/scanner.go:15656
		switch lex.data[(lex.p)] {
		case 78:
			goto tr631
		case 86:
			goto tr632
		case 92:
			goto st96
		case 96:
			goto tr407
		case 110:
			goto tr631
		case 118:
			goto tr632
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr631:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st401
	st401:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof401
		}
	st_case_401:
		// line internal/php8/scanner.go:15701
		switch lex.data[(lex.p)] {
		case 84:
			goto tr633
		case 92:
			goto st96
		case 96:
			goto tr407
		case 116:
			goto tr633
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr632:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st402
	st402:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof402
		}
	st_case_402:
		// line internal/php8/scanner.go:15742
		switch lex.data[(lex.p)] {
		case 65:
			goto tr634
		case 92:
			goto st96
		case 96:
			goto tr407
		case 97:
			goto tr634
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr634:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st403
	st403:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof403
		}
	st_case_403:
		// line internal/php8/scanner.go:15783
		switch lex.data[(lex.p)] {
		case 84:
			goto tr635
		case 92:
			goto st96
		case 96:
			goto tr407
		case 116:
			goto tr635
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr635:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st404
	st404:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof404
		}
	st_case_404:
		// line internal/php8/scanner.go:15824
		switch lex.data[(lex.p)] {
		case 69:
			goto tr636
		case 92:
			goto st96
		case 96:
			goto tr407
		case 101:
			goto tr636
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr636:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:267
		lex.act = 64
		goto st405
	st405:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof405
		}
	st_case_405:
		// line internal/php8/scanner.go:15865
		switch lex.data[(lex.p)] {
		case 40:
			goto st120
		case 92:
			goto st96
		case 96:
			goto tr637
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr637
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr637
				}
			case lex.data[(lex.p)] >= 91:
				goto tr637
			}
		default:
			goto tr637
		}
		goto tr293
	st120:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof120
		}
	st_case_120:
		switch lex.data[(lex.p)] {
		case 83:
			goto st121
		case 115:
			goto st121
		}
		goto tr183
	st121:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof121
		}
	st_case_121:
		switch lex.data[(lex.p)] {
		case 69:
			goto st122
		case 101:
			goto st122
		}
		goto tr183
	st122:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof122
		}
	st_case_122:
		switch lex.data[(lex.p)] {
		case 84:
			goto st123
		case 116:
			goto st123
		}
		goto tr183
	st123:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof123
		}
	st_case_123:
		if lex.data[(lex.p)] == 41 {
			goto tr187
		}
		goto tr183
	tr630:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st406
	st406:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof406
		}
	st_case_406:
		// line internal/php8/scanner.go:15949
		switch lex.data[(lex.p)] {
		case 84:
			goto tr639
		case 92:
			goto st96
		case 96:
			goto tr407
		case 116:
			goto tr639
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr639:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st407
	st407:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof407
		}
	st_case_407:
		// line internal/php8/scanner.go:15990
		switch lex.data[(lex.p)] {
		case 69:
			goto tr640
		case 92:
			goto st96
		case 96:
			goto tr407
		case 101:
			goto tr640
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr640:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st408
	st408:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof408
		}
	st_case_408:
		// line internal/php8/scanner.go:16031
		switch lex.data[(lex.p)] {
		case 67:
			goto tr641
		case 92:
			goto st96
		case 96:
			goto tr407
		case 99:
			goto tr641
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr641:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st409
	st409:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof409
		}
	st_case_409:
		// line internal/php8/scanner.go:16072
		switch lex.data[(lex.p)] {
		case 84:
			goto tr642
		case 92:
			goto st96
		case 96:
			goto tr407
		case 116:
			goto tr642
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr642:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st410
	st410:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof410
		}
	st_case_410:
		// line internal/php8/scanner.go:16113
		switch lex.data[(lex.p)] {
		case 69:
			goto tr643
		case 92:
			goto st96
		case 96:
			goto tr407
		case 101:
			goto tr643
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr643:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st411
	st411:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof411
		}
	st_case_411:
		// line internal/php8/scanner.go:16154
		switch lex.data[(lex.p)] {
		case 68:
			goto tr644
		case 92:
			goto st96
		case 96:
			goto tr407
		case 100:
			goto tr644
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr644:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:270
		lex.act = 67
		goto st412
	st412:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof412
		}
	st_case_412:
		// line internal/php8/scanner.go:16195
		switch lex.data[(lex.p)] {
		case 40:
			goto st124
		case 92:
			goto st96
		case 96:
			goto tr645
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr645
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr645
				}
			case lex.data[(lex.p)] >= 91:
				goto tr645
			}
		default:
			goto tr645
		}
		goto tr293
	st124:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof124
		}
	st_case_124:
		switch lex.data[(lex.p)] {
		case 83:
			goto st125
		case 115:
			goto st125
		}
		goto tr188
	st125:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof125
		}
	st_case_125:
		switch lex.data[(lex.p)] {
		case 69:
			goto st126
		case 101:
			goto st126
		}
		goto tr188
	st126:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof126
		}
	st_case_126:
		switch lex.data[(lex.p)] {
		case 84:
			goto st127
		case 116:
			goto st127
		}
		goto tr188
	st127:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof127
		}
	st_case_127:
		if lex.data[(lex.p)] == 41 {
			goto tr192
		}
		goto tr188
	tr628:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st413
	st413:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof413
		}
	st_case_413:
		// line internal/php8/scanner.go:16279
		switch lex.data[(lex.p)] {
		case 66:
			goto tr647
		case 92:
			goto st96
		case 96:
			goto tr407
		case 98:
			goto tr647
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr647:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st414
	st414:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof414
		}
	st_case_414:
		// line internal/php8/scanner.go:16320
		switch lex.data[(lex.p)] {
		case 76:
			goto tr648
		case 92:
			goto st96
		case 96:
			goto tr407
		case 108:
			goto tr648
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr648:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st415
	st415:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof415
		}
	st_case_415:
		// line internal/php8/scanner.go:16361
		switch lex.data[(lex.p)] {
		case 73:
			goto tr649
		case 92:
			goto st96
		case 96:
			goto tr407
		case 105:
			goto tr649
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr649:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st416
	st416:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof416
		}
	st_case_416:
		// line internal/php8/scanner.go:16402
		switch lex.data[(lex.p)] {
		case 67:
			goto tr650
		case 92:
			goto st96
		case 96:
			goto tr407
		case 99:
			goto tr650
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr650:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:268
		lex.act = 65
		goto st417
	st417:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof417
		}
	st_case_417:
		// line internal/php8/scanner.go:16443
		switch lex.data[(lex.p)] {
		case 40:
			goto st128
		case 92:
			goto st96
		case 96:
			goto tr651
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr651
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr651
				}
			case lex.data[(lex.p)] >= 91:
				goto tr651
			}
		default:
			goto tr651
		}
		goto tr293
	st128:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof128
		}
	st_case_128:
		switch lex.data[(lex.p)] {
		case 83:
			goto st129
		case 115:
			goto st129
		}
		goto tr193
	st129:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof129
		}
	st_case_129:
		switch lex.data[(lex.p)] {
		case 69:
			goto st130
		case 101:
			goto st130
		}
		goto tr193
	st130:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof130
		}
	st_case_130:
		switch lex.data[(lex.p)] {
		case 84:
			goto st131
		case 116:
			goto st131
		}
		goto tr193
	st131:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof131
		}
	st_case_131:
		if lex.data[(lex.p)] == 41 {
			goto tr197
		}
		goto tr193
	tr300:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st418
	st418:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof418
		}
	st_case_418:
		// line internal/php8/scanner.go:16527
		switch lex.data[(lex.p)] {
		case 69:
			goto tr653
		case 92:
			goto st96
		case 96:
			goto tr407
		case 101:
			goto tr653
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr653:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st419
	st419:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof419
		}
	st_case_419:
		// line internal/php8/scanner.go:16568
		switch lex.data[(lex.p)] {
		case 65:
			goto tr654
		case 81:
			goto tr655
		case 84:
			goto tr656
		case 92:
			goto st96
		case 96:
			goto tr407
		case 97:
			goto tr654
		case 113:
			goto tr655
		case 116:
			goto tr656
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr654:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st420
	st420:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof420
		}
	st_case_420:
		// line internal/php8/scanner.go:16617
		switch lex.data[(lex.p)] {
		case 68:
			goto tr657
		case 92:
			goto st96
		case 96:
			goto tr407
		case 100:
			goto tr657
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr657:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st421
	st421:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof421
		}
	st_case_421:
		// line internal/php8/scanner.go:16658
		switch lex.data[(lex.p)] {
		case 79:
			goto tr658
		case 92:
			goto st96
		case 96:
			goto tr407
		case 111:
			goto tr658
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr658:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st422
	st422:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof422
		}
	st_case_422:
		// line internal/php8/scanner.go:16699
		switch lex.data[(lex.p)] {
		case 78:
			goto tr659
		case 92:
			goto st96
		case 96:
			goto tr407
		case 110:
			goto tr659
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr659:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st423
	st423:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof423
		}
	st_case_423:
		// line internal/php8/scanner.go:16740
		switch lex.data[(lex.p)] {
		case 76:
			goto tr660
		case 92:
			goto st96
		case 96:
			goto tr407
		case 108:
			goto tr660
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr660:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st424
	st424:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof424
		}
	st_case_424:
		// line internal/php8/scanner.go:16781
		switch lex.data[(lex.p)] {
		case 89:
			goto tr661
		case 92:
			goto st96
		case 96:
			goto tr407
		case 121:
			goto tr661
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr655:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st425
	st425:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof425
		}
	st_case_425:
		// line internal/php8/scanner.go:16822
		switch lex.data[(lex.p)] {
		case 85:
			goto tr662
		case 92:
			goto st96
		case 96:
			goto tr407
		case 117:
			goto tr662
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr662:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st426
	st426:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof426
		}
	st_case_426:
		// line internal/php8/scanner.go:16863
		switch lex.data[(lex.p)] {
		case 73:
			goto tr663
		case 92:
			goto st96
		case 96:
			goto tr407
		case 105:
			goto tr663
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr663:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st427
	st427:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof427
		}
	st_case_427:
		// line internal/php8/scanner.go:16904
		switch lex.data[(lex.p)] {
		case 82:
			goto tr664
		case 92:
			goto st96
		case 96:
			goto tr407
		case 114:
			goto tr664
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr664:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st428
	st428:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof428
		}
	st_case_428:
		// line internal/php8/scanner.go:16945
		switch lex.data[(lex.p)] {
		case 69:
			goto tr665
		case 92:
			goto st96
		case 96:
			goto tr407
		case 101:
			goto tr665
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr665:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:290
		lex.act = 87
		goto st429
	st429:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof429
		}
	st_case_429:
		// line internal/php8/scanner.go:16986
		switch lex.data[(lex.p)] {
		case 92:
			goto st96
		case 95:
			goto tr667
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr666
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 96:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr666
				}
			case lex.data[(lex.p)] >= 91:
				goto tr666
			}
		default:
			goto tr666
		}
		goto tr293
	tr667:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st430
	st430:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof430
		}
	st_case_430:
		// line internal/php8/scanner.go:17023
		switch lex.data[(lex.p)] {
		case 79:
			goto tr668
		case 92:
			goto st96
		case 96:
			goto tr407
		case 111:
			goto tr668
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr668:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st431
	st431:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof431
		}
	st_case_431:
		// line internal/php8/scanner.go:17064
		switch lex.data[(lex.p)] {
		case 78:
			goto tr669
		case 92:
			goto st96
		case 96:
			goto tr407
		case 110:
			goto tr669
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr669:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st432
	st432:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof432
		}
	st_case_432:
		// line internal/php8/scanner.go:17105
		switch lex.data[(lex.p)] {
		case 67:
			goto tr670
		case 92:
			goto st96
		case 96:
			goto tr407
		case 99:
			goto tr670
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr670:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st433
	st433:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof433
		}
	st_case_433:
		// line internal/php8/scanner.go:17146
		switch lex.data[(lex.p)] {
		case 69:
			goto tr671
		case 92:
			goto st96
		case 96:
			goto tr407
		case 101:
			goto tr671
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr656:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st434
	st434:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof434
		}
	st_case_434:
		// line internal/php8/scanner.go:17187
		switch lex.data[(lex.p)] {
		case 85:
			goto tr672
		case 92:
			goto st96
		case 96:
			goto tr407
		case 117:
			goto tr672
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr672:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st435
	st435:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof435
		}
	st_case_435:
		// line internal/php8/scanner.go:17228
		switch lex.data[(lex.p)] {
		case 82:
			goto tr673
		case 92:
			goto st96
		case 96:
			goto tr407
		case 114:
			goto tr673
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr673:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st436
	st436:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof436
		}
	st_case_436:
		// line internal/php8/scanner.go:17269
		switch lex.data[(lex.p)] {
		case 78:
			goto tr674
		case 92:
			goto st96
		case 96:
			goto tr407
		case 110:
			goto tr674
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr301:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st437
	st437:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof437
		}
	st_case_437:
		// line internal/php8/scanner.go:17310
		switch lex.data[(lex.p)] {
		case 84:
			goto tr675
		case 87:
			goto tr676
		case 92:
			goto st96
		case 96:
			goto tr407
		case 116:
			goto tr675
		case 119:
			goto tr676
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr675:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st438
	st438:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof438
		}
	st_case_438:
		// line internal/php8/scanner.go:17355
		switch lex.data[(lex.p)] {
		case 65:
			goto tr677
		case 92:
			goto st96
		case 96:
			goto tr407
		case 97:
			goto tr677
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr677:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st439
	st439:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof439
		}
	st_case_439:
		// line internal/php8/scanner.go:17396
		switch lex.data[(lex.p)] {
		case 84:
			goto tr678
		case 92:
			goto st96
		case 96:
			goto tr407
		case 116:
			goto tr678
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr678:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st440
	st440:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof440
		}
	st_case_440:
		// line internal/php8/scanner.go:17437
		switch lex.data[(lex.p)] {
		case 73:
			goto tr679
		case 92:
			goto st96
		case 96:
			goto tr407
		case 105:
			goto tr679
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr679:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st441
	st441:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof441
		}
	st_case_441:
		// line internal/php8/scanner.go:17478
		switch lex.data[(lex.p)] {
		case 67:
			goto tr680
		case 92:
			goto st96
		case 96:
			goto tr407
		case 99:
			goto tr680
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr676:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st442
	st442:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof442
		}
	st_case_442:
		// line internal/php8/scanner.go:17519
		switch lex.data[(lex.p)] {
		case 73:
			goto tr681
		case 92:
			goto st96
		case 96:
			goto tr407
		case 105:
			goto tr681
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr681:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st443
	st443:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof443
		}
	st_case_443:
		// line internal/php8/scanner.go:17560
		switch lex.data[(lex.p)] {
		case 84:
			goto tr682
		case 92:
			goto st96
		case 96:
			goto tr407
		case 116:
			goto tr682
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr682:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st444
	st444:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof444
		}
	st_case_444:
		// line internal/php8/scanner.go:17601
		switch lex.data[(lex.p)] {
		case 67:
			goto tr683
		case 92:
			goto st96
		case 96:
			goto tr407
		case 99:
			goto tr683
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr683:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st445
	st445:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof445
		}
	st_case_445:
		// line internal/php8/scanner.go:17642
		switch lex.data[(lex.p)] {
		case 72:
			goto tr684
		case 92:
			goto st96
		case 96:
			goto tr407
		case 104:
			goto tr684
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr302:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st446
	st446:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof446
		}
	st_case_446:
		// line internal/php8/scanner.go:17683
		switch lex.data[(lex.p)] {
		case 72:
			goto tr685
		case 82:
			goto tr686
		case 92:
			goto st96
		case 96:
			goto tr407
		case 104:
			goto tr685
		case 114:
			goto tr686
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr685:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st447
	st447:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof447
		}
	st_case_447:
		// line internal/php8/scanner.go:17728
		switch lex.data[(lex.p)] {
		case 82:
			goto tr687
		case 92:
			goto st96
		case 96:
			goto tr407
		case 114:
			goto tr687
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr687:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st448
	st448:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof448
		}
	st_case_448:
		// line internal/php8/scanner.go:17769
		switch lex.data[(lex.p)] {
		case 79:
			goto tr688
		case 92:
			goto st96
		case 96:
			goto tr407
		case 111:
			goto tr688
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr688:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st449
	st449:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof449
		}
	st_case_449:
		// line internal/php8/scanner.go:17810
		switch lex.data[(lex.p)] {
		case 87:
			goto tr689
		case 92:
			goto st96
		case 96:
			goto tr407
		case 119:
			goto tr689
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr686:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st450
	st450:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof450
		}
	st_case_450:
		// line internal/php8/scanner.go:17851
		switch lex.data[(lex.p)] {
		case 65:
			goto tr690
		case 89:
			goto tr691
		case 92:
			goto st96
		case 96:
			goto tr407
		case 97:
			goto tr690
		case 121:
			goto tr691
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr690:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st451
	st451:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof451
		}
	st_case_451:
		// line internal/php8/scanner.go:17896
		switch lex.data[(lex.p)] {
		case 73:
			goto tr692
		case 92:
			goto st96
		case 96:
			goto tr407
		case 105:
			goto tr692
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr692:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st452
	st452:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof452
		}
	st_case_452:
		// line internal/php8/scanner.go:17937
		switch lex.data[(lex.p)] {
		case 84:
			goto tr693
		case 92:
			goto st96
		case 96:
			goto tr407
		case 116:
			goto tr693
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr303:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st453
	st453:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof453
		}
	st_case_453:
		// line internal/php8/scanner.go:17978
		switch lex.data[(lex.p)] {
		case 78:
			goto tr694
		case 83:
			goto tr695
		case 92:
			goto st96
		case 96:
			goto tr407
		case 110:
			goto tr694
		case 115:
			goto tr695
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr694:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st454
	st454:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof454
		}
	st_case_454:
		// line internal/php8/scanner.go:18023
		switch lex.data[(lex.p)] {
		case 83:
			goto tr696
		case 92:
			goto st96
		case 96:
			goto tr407
		case 115:
			goto tr696
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr696:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st455
	st455:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof455
		}
	st_case_455:
		// line internal/php8/scanner.go:18064
		switch lex.data[(lex.p)] {
		case 69:
			goto tr697
		case 92:
			goto st96
		case 96:
			goto tr407
		case 101:
			goto tr697
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr697:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st456
	st456:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof456
		}
	st_case_456:
		// line internal/php8/scanner.go:18105
		switch lex.data[(lex.p)] {
		case 84:
			goto tr698
		case 92:
			goto st96
		case 96:
			goto tr407
		case 116:
			goto tr698
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr695:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st457
	st457:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof457
		}
	st_case_457:
		// line internal/php8/scanner.go:18146
		switch lex.data[(lex.p)] {
		case 69:
			goto tr699
		case 92:
			goto st96
		case 96:
			goto tr407
		case 101:
			goto tr699
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr304:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st458
	st458:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof458
		}
	st_case_458:
		// line internal/php8/scanner.go:18187
		switch lex.data[(lex.p)] {
		case 65:
			goto tr700
		case 92:
			goto st96
		case 96:
			goto tr407
		case 97:
			goto tr700
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr700:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st459
	st459:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof459
		}
	st_case_459:
		// line internal/php8/scanner.go:18228
		switch lex.data[(lex.p)] {
		case 82:
			goto tr701
		case 92:
			goto st96
		case 96:
			goto tr407
		case 114:
			goto tr701
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr305:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st460
	st460:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof460
		}
	st_case_460:
		// line internal/php8/scanner.go:18269
		switch lex.data[(lex.p)] {
		case 72:
			goto tr702
		case 92:
			goto st96
		case 96:
			goto tr407
		case 104:
			goto tr702
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr702:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st461
	st461:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof461
		}
	st_case_461:
		// line internal/php8/scanner.go:18310
		switch lex.data[(lex.p)] {
		case 73:
			goto tr703
		case 92:
			goto st96
		case 96:
			goto tr407
		case 105:
			goto tr703
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr703:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st462
	st462:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof462
		}
	st_case_462:
		// line internal/php8/scanner.go:18351
		switch lex.data[(lex.p)] {
		case 76:
			goto tr704
		case 92:
			goto st96
		case 96:
			goto tr407
		case 108:
			goto tr704
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr704:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st463
	st463:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof463
		}
	st_case_463:
		// line internal/php8/scanner.go:18392
		switch lex.data[(lex.p)] {
		case 69:
			goto tr705
		case 92:
			goto st96
		case 96:
			goto tr407
		case 101:
			goto tr705
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr306:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st464
	st464:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof464
		}
	st_case_464:
		// line internal/php8/scanner.go:18433
		switch lex.data[(lex.p)] {
		case 79:
			goto tr706
		case 92:
			goto st96
		case 96:
			goto tr407
		case 111:
			goto tr706
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr706:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st465
	st465:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof465
		}
	st_case_465:
		// line internal/php8/scanner.go:18474
		switch lex.data[(lex.p)] {
		case 82:
			goto tr707
		case 92:
			goto st96
		case 96:
			goto tr407
		case 114:
			goto tr707
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr307:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st466
	st466:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof466
		}
	st_case_466:
		// line internal/php8/scanner.go:18515
		switch lex.data[(lex.p)] {
		case 73:
			goto tr708
		case 92:
			goto st96
		case 96:
			goto tr407
		case 105:
			goto tr708
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr708:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st467
	st467:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof467
		}
	st_case_467:
		// line internal/php8/scanner.go:18556
		switch lex.data[(lex.p)] {
		case 69:
			goto tr709
		case 92:
			goto st96
		case 96:
			goto tr407
		case 101:
			goto tr709
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr709:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st468
	st468:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof468
		}
	st_case_468:
		// line internal/php8/scanner.go:18597
		switch lex.data[(lex.p)] {
		case 76:
			goto tr710
		case 92:
			goto st96
		case 96:
			goto tr407
		case 108:
			goto tr710
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr710:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st469
	st469:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof469
		}
	st_case_469:
		// line internal/php8/scanner.go:18638
		switch lex.data[(lex.p)] {
		case 68:
			goto tr711
		case 92:
			goto st96
		case 96:
			goto tr407
		case 100:
			goto tr711
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr711:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:287
		lex.act = 84
		goto st470
	st470:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof470
		}
	st_case_470:
		// line internal/php8/scanner.go:18679
		switch lex.data[(lex.p)] {
		case 10:
			goto tr200
		case 13:
			goto tr201
		case 32:
			goto st132
		case 92:
			goto st96
		case 96:
			goto tr712
		}
		switch {
		case lex.data[(lex.p)] < 14:
			switch {
			case lex.data[(lex.p)] > 8:
				if 9 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 12 {
					goto st132
				}
			default:
				goto tr712
			}
		case lex.data[(lex.p)] > 47:
			switch {
			case lex.data[(lex.p)] < 91:
				if 58 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 64 {
					goto tr712
				}
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr712
				}
			default:
				goto tr712
			}
		default:
			goto tr712
		}
		goto tr293
	tr203:
		// line internal/php8/scanner.rl:54

		goto st132
	st132:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof132
		}
	st_case_132:
		// line internal/php8/scanner.go:18728
		switch lex.data[(lex.p)] {
		case 10:
			goto tr200
		case 13:
			goto tr201
		case 32:
			goto st132
		case 70:
			goto st135
		case 102:
			goto st135
		}
		if 9 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 12 {
			goto st132
		}
		goto tr198
	tr200:
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st133
	tr204:
		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st133
	st133:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof133
		}
	st_case_133:
		// line internal/php8/scanner.go:18776
		switch lex.data[(lex.p)] {
		case 10:
			goto tr204
		case 13:
			goto tr205
		case 32:
			goto tr203
		case 70:
			goto tr206
		case 102:
			goto tr206
		}
		if 9 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 12 {
			goto tr203
		}
		goto tr198
	tr201:
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st134
	tr205:
		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st134
	st134:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof134
		}
	st_case_134:
		// line internal/php8/scanner.go:18824
		if lex.data[(lex.p)] == 10 {
			goto tr200
		}
		goto tr198
	tr206:
		// line internal/php8/scanner.rl:54

		goto st135
	st135:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof135
		}
	st_case_135:
		// line internal/php8/scanner.go:18838
		switch lex.data[(lex.p)] {
		case 82:
			goto st136
		case 114:
			goto st136
		}
		goto tr198
	st136:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof136
		}
	st_case_136:
		switch lex.data[(lex.p)] {
		case 79:
			goto st137
		case 111:
			goto st137
		}
		goto tr198
	st137:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof137
		}
	st_case_137:
		switch lex.data[(lex.p)] {
		case 77:
			goto tr209
		case 109:
			goto tr209
		}
		goto tr198
	st471:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof471
		}
	st_case_471:
		if lex.data[(lex.p)] == 96 {
			goto tr713
		}
		switch {
		case lex.data[(lex.p)] < 91:
			if lex.data[(lex.p)] <= 64 {
				goto tr713
			}
		case lex.data[(lex.p)] > 94:
			if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
				goto tr713
			}
		default:
			goto tr713
		}
		goto tr211
	tr211:
		// line NONE:1
		lex.te = (lex.p) + 1

		goto st472
	st472:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof472
		}
	st_case_472:
		// line internal/php8/scanner.go:18901
		switch lex.data[(lex.p)] {
		case 92:
			goto st138
		case 96:
			goto tr714
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr714
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr714
				}
			case lex.data[(lex.p)] >= 91:
				goto tr714
			}
		default:
			goto tr714
		}
		goto tr211
	st138:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof138
		}
	st_case_138:
		if lex.data[(lex.p)] == 96 {
			goto tr210
		}
		switch {
		case lex.data[(lex.p)] < 91:
			if lex.data[(lex.p)] <= 64 {
				goto tr210
			}
		case lex.data[(lex.p)] > 94:
			if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
				goto tr210
			}
		default:
			goto tr210
		}
		goto tr211
	st473:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof473
		}
	st_case_473:
		if lex.data[(lex.p)] == 61 {
			goto tr716
		}
		goto tr322
	tr310:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st474
	st474:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof474
		}
	st_case_474:
		// line internal/php8/scanner.go:18968
		switch lex.data[(lex.p)] {
		case 92:
			goto st96
		case 95:
			goto tr717
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 96:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr717:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st475
	st475:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof475
		}
	st_case_475:
		// line internal/php8/scanner.go:19005
		switch lex.data[(lex.p)] {
		case 67:
			goto tr718
		case 68:
			goto tr719
		case 70:
			goto tr720
		case 72:
			goto tr721
		case 76:
			goto tr722
		case 77:
			goto tr723
		case 78:
			goto tr724
		case 84:
			goto tr725
		case 92:
			goto st96
		case 96:
			goto tr407
		case 99:
			goto tr718
		case 100:
			goto tr719
		case 102:
			goto tr720
		case 104:
			goto tr721
		case 108:
			goto tr722
		case 109:
			goto tr723
		case 110:
			goto tr724
		case 116:
			goto tr725
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr718:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st476
	st476:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof476
		}
	st_case_476:
		// line internal/php8/scanner.go:19074
		switch lex.data[(lex.p)] {
		case 76:
			goto tr726
		case 92:
			goto st96
		case 96:
			goto tr407
		case 108:
			goto tr726
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr726:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st477
	st477:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof477
		}
	st_case_477:
		// line internal/php8/scanner.go:19115
		switch lex.data[(lex.p)] {
		case 65:
			goto tr727
		case 92:
			goto st96
		case 96:
			goto tr407
		case 97:
			goto tr727
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr727:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st478
	st478:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof478
		}
	st_case_478:
		// line internal/php8/scanner.go:19156
		switch lex.data[(lex.p)] {
		case 83:
			goto tr728
		case 92:
			goto st96
		case 96:
			goto tr407
		case 115:
			goto tr728
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr728:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st479
	st479:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof479
		}
	st_case_479:
		// line internal/php8/scanner.go:19197
		switch lex.data[(lex.p)] {
		case 83:
			goto tr729
		case 92:
			goto st96
		case 96:
			goto tr407
		case 115:
			goto tr729
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr729:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st480
	st480:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof480
		}
	st_case_480:
		// line internal/php8/scanner.go:19238
		switch lex.data[(lex.p)] {
		case 92:
			goto st96
		case 95:
			goto tr730
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 96:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr730:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st481
	st481:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof481
		}
	st_case_481:
		// line internal/php8/scanner.go:19275
		switch lex.data[(lex.p)] {
		case 92:
			goto st96
		case 95:
			goto tr731
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 96:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr719:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st482
	st482:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof482
		}
	st_case_482:
		// line internal/php8/scanner.go:19312
		switch lex.data[(lex.p)] {
		case 73:
			goto tr732
		case 92:
			goto st96
		case 96:
			goto tr407
		case 105:
			goto tr732
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr732:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st483
	st483:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof483
		}
	st_case_483:
		// line internal/php8/scanner.go:19353
		switch lex.data[(lex.p)] {
		case 82:
			goto tr733
		case 92:
			goto st96
		case 96:
			goto tr407
		case 114:
			goto tr733
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr733:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st484
	st484:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof484
		}
	st_case_484:
		// line internal/php8/scanner.go:19394
		switch lex.data[(lex.p)] {
		case 92:
			goto st96
		case 95:
			goto tr734
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 96:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr734:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st485
	st485:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof485
		}
	st_case_485:
		// line internal/php8/scanner.go:19431
		switch lex.data[(lex.p)] {
		case 92:
			goto st96
		case 95:
			goto tr735
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 96:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr720:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st486
	st486:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof486
		}
	st_case_486:
		// line internal/php8/scanner.go:19468
		switch lex.data[(lex.p)] {
		case 73:
			goto tr736
		case 85:
			goto tr737
		case 92:
			goto st96
		case 96:
			goto tr407
		case 105:
			goto tr736
		case 117:
			goto tr737
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr736:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st487
	st487:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof487
		}
	st_case_487:
		// line internal/php8/scanner.go:19513
		switch lex.data[(lex.p)] {
		case 76:
			goto tr738
		case 92:
			goto st96
		case 96:
			goto tr407
		case 108:
			goto tr738
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr738:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st488
	st488:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof488
		}
	st_case_488:
		// line internal/php8/scanner.go:19554
		switch lex.data[(lex.p)] {
		case 69:
			goto tr739
		case 92:
			goto st96
		case 96:
			goto tr407
		case 101:
			goto tr739
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr739:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st489
	st489:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof489
		}
	st_case_489:
		// line internal/php8/scanner.go:19595
		switch lex.data[(lex.p)] {
		case 92:
			goto st96
		case 95:
			goto tr740
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 96:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr740:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st490
	st490:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof490
		}
	st_case_490:
		// line internal/php8/scanner.go:19632
		switch lex.data[(lex.p)] {
		case 92:
			goto st96
		case 95:
			goto tr741
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 96:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr737:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st491
	st491:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof491
		}
	st_case_491:
		// line internal/php8/scanner.go:19669
		switch lex.data[(lex.p)] {
		case 78:
			goto tr742
		case 92:
			goto st96
		case 96:
			goto tr407
		case 110:
			goto tr742
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr742:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st492
	st492:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof492
		}
	st_case_492:
		// line internal/php8/scanner.go:19710
		switch lex.data[(lex.p)] {
		case 67:
			goto tr743
		case 92:
			goto st96
		case 96:
			goto tr407
		case 99:
			goto tr743
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr743:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st493
	st493:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof493
		}
	st_case_493:
		// line internal/php8/scanner.go:19751
		switch lex.data[(lex.p)] {
		case 84:
			goto tr744
		case 92:
			goto st96
		case 96:
			goto tr407
		case 116:
			goto tr744
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr744:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st494
	st494:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof494
		}
	st_case_494:
		// line internal/php8/scanner.go:19792
		switch lex.data[(lex.p)] {
		case 73:
			goto tr745
		case 92:
			goto st96
		case 96:
			goto tr407
		case 105:
			goto tr745
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr745:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st495
	st495:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof495
		}
	st_case_495:
		// line internal/php8/scanner.go:19833
		switch lex.data[(lex.p)] {
		case 79:
			goto tr746
		case 92:
			goto st96
		case 96:
			goto tr407
		case 111:
			goto tr746
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr746:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st496
	st496:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof496
		}
	st_case_496:
		// line internal/php8/scanner.go:19874
		switch lex.data[(lex.p)] {
		case 78:
			goto tr747
		case 92:
			goto st96
		case 96:
			goto tr407
		case 110:
			goto tr747
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr747:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st497
	st497:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof497
		}
	st_case_497:
		// line internal/php8/scanner.go:19915
		switch lex.data[(lex.p)] {
		case 92:
			goto st96
		case 95:
			goto tr748
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 96:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr748:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st498
	st498:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof498
		}
	st_case_498:
		// line internal/php8/scanner.go:19952
		switch lex.data[(lex.p)] {
		case 92:
			goto st96
		case 95:
			goto tr749
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 96:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr721:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st499
	st499:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof499
		}
	st_case_499:
		// line internal/php8/scanner.go:19989
		switch lex.data[(lex.p)] {
		case 65:
			goto tr750
		case 92:
			goto st96
		case 96:
			goto tr407
		case 97:
			goto tr750
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr750:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st500
	st500:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof500
		}
	st_case_500:
		// line internal/php8/scanner.go:20030
		switch lex.data[(lex.p)] {
		case 76:
			goto tr751
		case 92:
			goto st96
		case 96:
			goto tr407
		case 108:
			goto tr751
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr751:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st501
	st501:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof501
		}
	st_case_501:
		// line internal/php8/scanner.go:20071
		switch lex.data[(lex.p)] {
		case 84:
			goto tr752
		case 92:
			goto st96
		case 96:
			goto tr407
		case 116:
			goto tr752
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr752:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st502
	st502:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof502
		}
	st_case_502:
		// line internal/php8/scanner.go:20112
		switch lex.data[(lex.p)] {
		case 92:
			goto st96
		case 95:
			goto tr753
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 96:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr753:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st503
	st503:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof503
		}
	st_case_503:
		// line internal/php8/scanner.go:20149
		switch lex.data[(lex.p)] {
		case 67:
			goto tr754
		case 92:
			goto st96
		case 96:
			goto tr407
		case 99:
			goto tr754
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr754:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st504
	st504:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof504
		}
	st_case_504:
		// line internal/php8/scanner.go:20190
		switch lex.data[(lex.p)] {
		case 79:
			goto tr755
		case 92:
			goto st96
		case 96:
			goto tr407
		case 111:
			goto tr755
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr755:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st505
	st505:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof505
		}
	st_case_505:
		// line internal/php8/scanner.go:20231
		switch lex.data[(lex.p)] {
		case 77:
			goto tr756
		case 92:
			goto st96
		case 96:
			goto tr407
		case 109:
			goto tr756
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr756:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st506
	st506:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof506
		}
	st_case_506:
		// line internal/php8/scanner.go:20272
		switch lex.data[(lex.p)] {
		case 80:
			goto tr757
		case 92:
			goto st96
		case 96:
			goto tr407
		case 112:
			goto tr757
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr757:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st507
	st507:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof507
		}
	st_case_507:
		// line internal/php8/scanner.go:20313
		switch lex.data[(lex.p)] {
		case 73:
			goto tr758
		case 92:
			goto st96
		case 96:
			goto tr407
		case 105:
			goto tr758
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr758:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st508
	st508:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof508
		}
	st_case_508:
		// line internal/php8/scanner.go:20354
		switch lex.data[(lex.p)] {
		case 76:
			goto tr759
		case 92:
			goto st96
		case 96:
			goto tr407
		case 108:
			goto tr759
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr759:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st509
	st509:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof509
		}
	st_case_509:
		// line internal/php8/scanner.go:20395
		switch lex.data[(lex.p)] {
		case 69:
			goto tr760
		case 92:
			goto st96
		case 96:
			goto tr407
		case 101:
			goto tr760
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr760:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st510
	st510:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof510
		}
	st_case_510:
		// line internal/php8/scanner.go:20436
		switch lex.data[(lex.p)] {
		case 82:
			goto tr761
		case 92:
			goto st96
		case 96:
			goto tr407
		case 114:
			goto tr761
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr722:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st511
	st511:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof511
		}
	st_case_511:
		// line internal/php8/scanner.go:20477
		switch lex.data[(lex.p)] {
		case 73:
			goto tr762
		case 92:
			goto st96
		case 96:
			goto tr407
		case 105:
			goto tr762
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr762:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st512
	st512:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof512
		}
	st_case_512:
		// line internal/php8/scanner.go:20518
		switch lex.data[(lex.p)] {
		case 78:
			goto tr763
		case 92:
			goto st96
		case 96:
			goto tr407
		case 110:
			goto tr763
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr763:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st513
	st513:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof513
		}
	st_case_513:
		// line internal/php8/scanner.go:20559
		switch lex.data[(lex.p)] {
		case 69:
			goto tr764
		case 92:
			goto st96
		case 96:
			goto tr407
		case 101:
			goto tr764
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr764:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st514
	st514:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof514
		}
	st_case_514:
		// line internal/php8/scanner.go:20600
		switch lex.data[(lex.p)] {
		case 92:
			goto st96
		case 95:
			goto tr765
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 96:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr765:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st515
	st515:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof515
		}
	st_case_515:
		// line internal/php8/scanner.go:20637
		switch lex.data[(lex.p)] {
		case 92:
			goto st96
		case 95:
			goto tr766
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 96:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr723:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st516
	st516:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof516
		}
	st_case_516:
		// line internal/php8/scanner.go:20674
		switch lex.data[(lex.p)] {
		case 69:
			goto tr767
		case 92:
			goto st96
		case 96:
			goto tr407
		case 101:
			goto tr767
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr767:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st517
	st517:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof517
		}
	st_case_517:
		// line internal/php8/scanner.go:20715
		switch lex.data[(lex.p)] {
		case 84:
			goto tr768
		case 92:
			goto st96
		case 96:
			goto tr407
		case 116:
			goto tr768
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr768:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st518
	st518:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof518
		}
	st_case_518:
		// line internal/php8/scanner.go:20756
		switch lex.data[(lex.p)] {
		case 72:
			goto tr769
		case 92:
			goto st96
		case 96:
			goto tr407
		case 104:
			goto tr769
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr769:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st519
	st519:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof519
		}
	st_case_519:
		// line internal/php8/scanner.go:20797
		switch lex.data[(lex.p)] {
		case 79:
			goto tr770
		case 92:
			goto st96
		case 96:
			goto tr407
		case 111:
			goto tr770
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr770:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st520
	st520:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof520
		}
	st_case_520:
		// line internal/php8/scanner.go:20838
		switch lex.data[(lex.p)] {
		case 68:
			goto tr771
		case 92:
			goto st96
		case 96:
			goto tr407
		case 100:
			goto tr771
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr771:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st521
	st521:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof521
		}
	st_case_521:
		// line internal/php8/scanner.go:20879
		switch lex.data[(lex.p)] {
		case 92:
			goto st96
		case 95:
			goto tr772
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 96:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr772:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st522
	st522:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof522
		}
	st_case_522:
		// line internal/php8/scanner.go:20916
		switch lex.data[(lex.p)] {
		case 92:
			goto st96
		case 95:
			goto tr773
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 96:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr724:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st523
	st523:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof523
		}
	st_case_523:
		// line internal/php8/scanner.go:20953
		switch lex.data[(lex.p)] {
		case 65:
			goto tr774
		case 92:
			goto st96
		case 96:
			goto tr407
		case 97:
			goto tr774
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr774:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st524
	st524:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof524
		}
	st_case_524:
		// line internal/php8/scanner.go:20994
		switch lex.data[(lex.p)] {
		case 77:
			goto tr775
		case 92:
			goto st96
		case 96:
			goto tr407
		case 109:
			goto tr775
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr775:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st525
	st525:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof525
		}
	st_case_525:
		// line internal/php8/scanner.go:21035
		switch lex.data[(lex.p)] {
		case 69:
			goto tr776
		case 92:
			goto st96
		case 96:
			goto tr407
		case 101:
			goto tr776
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr776:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st526
	st526:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof526
		}
	st_case_526:
		// line internal/php8/scanner.go:21076
		switch lex.data[(lex.p)] {
		case 83:
			goto tr777
		case 92:
			goto st96
		case 96:
			goto tr407
		case 115:
			goto tr777
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr777:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st527
	st527:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof527
		}
	st_case_527:
		// line internal/php8/scanner.go:21117
		switch lex.data[(lex.p)] {
		case 80:
			goto tr778
		case 92:
			goto st96
		case 96:
			goto tr407
		case 112:
			goto tr778
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr778:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st528
	st528:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof528
		}
	st_case_528:
		// line internal/php8/scanner.go:21158
		switch lex.data[(lex.p)] {
		case 65:
			goto tr779
		case 92:
			goto st96
		case 96:
			goto tr407
		case 97:
			goto tr779
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr779:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st529
	st529:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof529
		}
	st_case_529:
		// line internal/php8/scanner.go:21199
		switch lex.data[(lex.p)] {
		case 67:
			goto tr780
		case 92:
			goto st96
		case 96:
			goto tr407
		case 99:
			goto tr780
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr780:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st530
	st530:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof530
		}
	st_case_530:
		// line internal/php8/scanner.go:21240
		switch lex.data[(lex.p)] {
		case 69:
			goto tr781
		case 92:
			goto st96
		case 96:
			goto tr407
		case 101:
			goto tr781
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr781:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st531
	st531:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof531
		}
	st_case_531:
		// line internal/php8/scanner.go:21281
		switch lex.data[(lex.p)] {
		case 92:
			goto st96
		case 95:
			goto tr782
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 96:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr782:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st532
	st532:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof532
		}
	st_case_532:
		// line internal/php8/scanner.go:21318
		switch lex.data[(lex.p)] {
		case 92:
			goto st96
		case 95:
			goto tr783
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 96:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr725:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st533
	st533:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof533
		}
	st_case_533:
		// line internal/php8/scanner.go:21355
		switch lex.data[(lex.p)] {
		case 82:
			goto tr784
		case 92:
			goto st96
		case 96:
			goto tr407
		case 114:
			goto tr784
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr784:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st534
	st534:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof534
		}
	st_case_534:
		// line internal/php8/scanner.go:21396
		switch lex.data[(lex.p)] {
		case 65:
			goto tr785
		case 92:
			goto st96
		case 96:
			goto tr407
		case 97:
			goto tr785
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr785:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st535
	st535:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof535
		}
	st_case_535:
		// line internal/php8/scanner.go:21437
		switch lex.data[(lex.p)] {
		case 73:
			goto tr786
		case 92:
			goto st96
		case 96:
			goto tr407
		case 105:
			goto tr786
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr786:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st536
	st536:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof536
		}
	st_case_536:
		// line internal/php8/scanner.go:21478
		switch lex.data[(lex.p)] {
		case 84:
			goto tr787
		case 92:
			goto st96
		case 96:
			goto tr407
		case 116:
			goto tr787
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr787:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st537
	st537:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof537
		}
	st_case_537:
		// line internal/php8/scanner.go:21519
		switch lex.data[(lex.p)] {
		case 92:
			goto st96
		case 95:
			goto tr788
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 96:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	tr788:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:389
		lex.act = 154
		goto st538
	st538:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof538
		}
	st_case_538:
		// line internal/php8/scanner.go:21556
		switch lex.data[(lex.p)] {
		case 92:
			goto st96
		case 95:
			goto tr789
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr407
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 96:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr407
				}
			case lex.data[(lex.p)] >= 91:
				goto tr407
			}
		default:
			goto tr407
		}
		goto tr293
	st539:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof539
		}
	st_case_539:
		switch lex.data[(lex.p)] {
		case 61:
			goto tr790
		case 124:
			goto tr791
		}
		goto tr322
	tr212:
		// line internal/php8/scanner.rl:424
		(lex.p) = (lex.te) - 1
		{
			lex.addFreeFloatingToken(tkn, token.T_WHITESPACE, lex.ts, lex.te)
		}
		goto st540
	tr214:
		// line internal/php8/scanner.rl:428
		(lex.p) = (lex.te) - 1
		{
			lex.ungetCnt(1)
			{
				goto st167
			}
		}
		goto st540
	tr215:
		// line internal/php8/scanner.rl:426
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_NULLSAFE_OBJECT_OPERATOR
			{
				(lex.p)++
				lex.cs = 540
				goto _out
			}
		}
		goto st540
	tr792:
		// line internal/php8/scanner.rl:428
		lex.te = (lex.p) + 1
		{
			lex.ungetCnt(1)
			{
				goto st167
			}
		}
		goto st540
	tr798:
		// line internal/php8/scanner.rl:424
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.addFreeFloatingToken(tkn, token.T_WHITESPACE, lex.ts, lex.te)
		}
		goto st540
	tr800:
		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:424
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.addFreeFloatingToken(tkn, token.T_WHITESPACE, lex.ts, lex.te)
		}
		goto st540
	tr804:
		// line internal/php8/scanner.rl:428
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.ungetCnt(1)
			{
				goto st167
			}
		}
		goto st540
	tr805:
		// line internal/php8/scanner.rl:425
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_OBJECT_OPERATOR
			{
				(lex.p)++
				lex.cs = 540
				goto _out
			}
		}
		goto st540
	tr807:
		lex.cs = 540
		// line internal/php8/scanner.rl:427
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.setTokenPosition(tkn)
			tok = token.T_STRING
			lex.cs = 167
			{
				(lex.p)++
				goto _out
			}
		}
		goto _again
	st540:
		// line NONE:1
		lex.ts = 0

		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof540
		}
	st_case_540:
		// line NONE:1
		lex.ts = (lex.p)

		// line internal/php8/scanner.go:21656
		switch lex.data[(lex.p)] {
		case 10:
			goto tr213
		case 13:
			goto tr794
		case 32:
			goto tr793
		case 45:
			goto st544
		case 63:
			goto tr796
		case 96:
			goto tr792
		}
		switch {
		case lex.data[(lex.p)] < 14:
			switch {
			case lex.data[(lex.p)] > 8:
				if 9 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 12 {
					goto tr793
				}
			default:
				goto tr792
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr792
				}
			case lex.data[(lex.p)] >= 91:
				goto tr792
			}
		default:
			goto tr792
		}
		goto st546
	tr801:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:54

		goto st541
	tr793:
		// line NONE:1
		lex.te = (lex.p) + 1

		goto st541
	st541:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof541
		}
	st_case_541:
		// line internal/php8/scanner.go:21711
		switch lex.data[(lex.p)] {
		case 10:
			goto tr213
		case 13:
			goto tr799
		case 32:
			goto tr793
		}
		if 9 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 12 {
			goto tr793
		}
		goto tr798
	tr213:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st542
	tr802:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st542
	st542:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof542
		}
	st_case_542:
		// line internal/php8/scanner.go:21761
		switch lex.data[(lex.p)] {
		case 10:
			goto tr802
		case 13:
			goto tr803
		case 32:
			goto tr801
		}
		if 9 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 12 {
			goto tr801
		}
		goto tr800
	tr799:
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st139
	tr803:
		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st139
	st139:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof139
		}
	st_case_139:
		// line internal/php8/scanner.go:21805
		if lex.data[(lex.p)] == 10 {
			goto tr213
		}
		goto tr212
	tr794:
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st543
	st543:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof543
		}
	st_case_543:
		// line internal/php8/scanner.go:21827
		if lex.data[(lex.p)] == 10 {
			goto tr213
		}
		goto tr804
	st544:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof544
		}
	st_case_544:
		if lex.data[(lex.p)] == 62 {
			goto tr805
		}
		goto tr804
	tr796:
		// line NONE:1
		lex.te = (lex.p) + 1

		goto st545
	st545:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof545
		}
	st_case_545:
		// line internal/php8/scanner.go:21851
		if lex.data[(lex.p)] == 45 {
			goto st140
		}
		goto tr804
	st140:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof140
		}
	st_case_140:
		if lex.data[(lex.p)] == 62 {
			goto tr215
		}
		goto tr214
	st546:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof546
		}
	st_case_546:
		if lex.data[(lex.p)] == 96 {
			goto tr807
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr807
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr807
				}
			case lex.data[(lex.p)] >= 91:
				goto tr807
			}
		default:
			goto tr807
		}
		goto st546
	tr811:
		lex.cs = 547
		// line NONE:1
		switch lex.act {
		case 0:
			{
				{
					goto st0
				}
			}
		case 167:
			{
				(lex.p) = (lex.te) - 1

				lex.setTokenPosition(tkn)
				tok = token.T_ENCAPSED_AND_WHITESPACE
				lex.cs = 570
				{
					(lex.p)++
					goto _out
				}
			}
		}

		goto _again
	tr812:
		lex.cs = 547
		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:432
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.setTokenPosition(tkn)
			tok = token.T_ENCAPSED_AND_WHITESPACE
			lex.cs = 570
			{
				(lex.p)++
				goto _out
			}
		}
		goto _again
	tr816:
		lex.cs = 547
		// line internal/php8/scanner.rl:432
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.setTokenPosition(tkn)
			tok = token.T_ENCAPSED_AND_WHITESPACE
			lex.cs = 570
			{
				(lex.p)++
				goto _out
			}
		}
		goto _again
	st547:
		// line NONE:1
		lex.ts = 0

		// line NONE:1
		lex.act = 0

		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof547
		}
	st_case_547:
		// line NONE:1
		lex.ts = (lex.p)

		// line internal/php8/scanner.go:21948
		_widec = int16(lex.data[(lex.p)])
		switch {
		case lex.data[(lex.p)] < 11:
			switch {
			case lex.data[(lex.p)] > 9:
				if 10 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 10 {
					_widec = 768 + (int16(lex.data[(lex.p)]) - 0)
					if lex.isNotHeredocEnd(lex.p) {
						_widec += 256
					}
				}
			default:
				_widec = 768 + (int16(lex.data[(lex.p)]) - 0)
				if lex.isNotHeredocEnd(lex.p) {
					_widec += 256
				}
			}
		case lex.data[(lex.p)] > 12:
			switch {
			case lex.data[(lex.p)] > 13:
				if 14 <= lex.data[(lex.p)] {
					_widec = 768 + (int16(lex.data[(lex.p)]) - 0)
					if lex.isNotHeredocEnd(lex.p) {
						_widec += 256
					}
				}
			case lex.data[(lex.p)] >= 13:
				_widec = 768 + (int16(lex.data[(lex.p)]) - 0)
				if lex.isNotHeredocEnd(lex.p) {
					_widec += 256
				}
			}
		default:
			_widec = 768 + (int16(lex.data[(lex.p)]) - 0)
			if lex.isNotHeredocEnd(lex.p) {
				_widec += 256
			}
		}
		switch _widec {
		case 1034:
			goto tr809
		case 1037:
			goto tr810
		}
		if 1024 <= _widec && _widec <= 1279 {
			goto tr808
		}
		goto st0
	st_case_0:
	st0:
		lex.cs = 0
		goto _out
	tr808:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:432
		lex.act = 167
		goto st548
	tr813:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:432
		lex.act = 167
		goto st548
	st548:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof548
		}
	st_case_548:
		// line internal/php8/scanner.go:22022
		_widec = int16(lex.data[(lex.p)])
		switch {
		case lex.data[(lex.p)] < 11:
			switch {
			case lex.data[(lex.p)] > 9:
				if 10 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 10 {
					_widec = 768 + (int16(lex.data[(lex.p)]) - 0)
					if lex.isNotHeredocEnd(lex.p) {
						_widec += 256
					}
				}
			default:
				_widec = 768 + (int16(lex.data[(lex.p)]) - 0)
				if lex.isNotHeredocEnd(lex.p) {
					_widec += 256
				}
			}
		case lex.data[(lex.p)] > 12:
			switch {
			case lex.data[(lex.p)] > 13:
				if 14 <= lex.data[(lex.p)] {
					_widec = 768 + (int16(lex.data[(lex.p)]) - 0)
					if lex.isNotHeredocEnd(lex.p) {
						_widec += 256
					}
				}
			case lex.data[(lex.p)] >= 13:
				_widec = 768 + (int16(lex.data[(lex.p)]) - 0)
				if lex.isNotHeredocEnd(lex.p) {
					_widec += 256
				}
			}
		default:
			_widec = 768 + (int16(lex.data[(lex.p)]) - 0)
			if lex.isNotHeredocEnd(lex.p) {
				_widec += 256
			}
		}
		switch _widec {
		case 1034:
			goto tr809
		case 1037:
			goto tr810
		}
		if 1024 <= _widec && _widec <= 1279 {
			goto tr808
		}
		goto tr811
	tr809:
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st549
	tr814:
		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st549
	st549:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof549
		}
	st_case_549:
		// line internal/php8/scanner.go:22102
		_widec = int16(lex.data[(lex.p)])
		switch {
		case lex.data[(lex.p)] < 11:
			switch {
			case lex.data[(lex.p)] > 9:
				if 10 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 10 {
					_widec = 768 + (int16(lex.data[(lex.p)]) - 0)
					if lex.isNotHeredocEnd(lex.p) {
						_widec += 256
					}
				}
			default:
				_widec = 768 + (int16(lex.data[(lex.p)]) - 0)
				if lex.isNotHeredocEnd(lex.p) {
					_widec += 256
				}
			}
		case lex.data[(lex.p)] > 12:
			switch {
			case lex.data[(lex.p)] > 13:
				if 14 <= lex.data[(lex.p)] {
					_widec = 768 + (int16(lex.data[(lex.p)]) - 0)
					if lex.isNotHeredocEnd(lex.p) {
						_widec += 256
					}
				}
			case lex.data[(lex.p)] >= 13:
				_widec = 768 + (int16(lex.data[(lex.p)]) - 0)
				if lex.isNotHeredocEnd(lex.p) {
					_widec += 256
				}
			}
		default:
			_widec = 768 + (int16(lex.data[(lex.p)]) - 0)
			if lex.isNotHeredocEnd(lex.p) {
				_widec += 256
			}
		}
		switch _widec {
		case 1034:
			goto tr814
		case 1037:
			goto tr815
		}
		if 1024 <= _widec && _widec <= 1279 {
			goto tr813
		}
		goto tr812
	tr810:
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st550
	tr815:
		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st550
	st550:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof550
		}
	st_case_550:
		// line internal/php8/scanner.go:22182
		_widec = int16(lex.data[(lex.p)])
		switch {
		case lex.data[(lex.p)] < 11:
			switch {
			case lex.data[(lex.p)] > 9:
				if 10 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 10 {
					_widec = 768 + (int16(lex.data[(lex.p)]) - 0)
					if lex.isNotHeredocEnd(lex.p) {
						_widec += 256
					}
				}
			default:
				_widec = 768 + (int16(lex.data[(lex.p)]) - 0)
				if lex.isNotHeredocEnd(lex.p) {
					_widec += 256
				}
			}
		case lex.data[(lex.p)] > 12:
			switch {
			case lex.data[(lex.p)] > 13:
				if 14 <= lex.data[(lex.p)] {
					_widec = 768 + (int16(lex.data[(lex.p)]) - 0)
					if lex.isNotHeredocEnd(lex.p) {
						_widec += 256
					}
				}
			case lex.data[(lex.p)] >= 13:
				_widec = 768 + (int16(lex.data[(lex.p)]) - 0)
				if lex.isNotHeredocEnd(lex.p) {
					_widec += 256
				}
			}
		default:
			_widec = 768 + (int16(lex.data[(lex.p)]) - 0)
			if lex.isNotHeredocEnd(lex.p) {
				_widec += 256
			}
		}
		switch _widec {
		case 1034:
			goto tr809
		case 1037:
			goto tr810
		}
		if 1024 <= _widec && _widec <= 1279 {
			goto tr808
		}
		goto tr816
	tr216:
		// line internal/php8/scanner.rl:441
		lex.te = (lex.p) + 1
		{
			lex.ungetCnt(1)
			lex.setTokenPosition(tkn)
			tok = token.T_CURLY_OPEN
			lex.call(551, 167)
			goto _out
		}
		goto st551
	tr824:
		// line internal/php8/scanner.rl:443
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.ungetCnt(1)
			{
				lex.growCallStack()
				{
					lex.stack[lex.top] = 551
					lex.top++
					goto st572
				}
			}
		}
		goto st551
	tr825:
		// line internal/php8/scanner.rl:442
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_DOLLAR_OPEN_CURLY_BRACES
			lex.call(551, 589)
			goto _out
		}
		goto st551
	tr826:
		lex.cs = 551
		// line NONE:1
		switch lex.act {
		case 168:
			{
				(lex.p) = (lex.te) - 1
				lex.ungetCnt(1)
				lex.setTokenPosition(tkn)
				tok = token.T_CURLY_OPEN
				lex.call(551, 167)
				goto _out
			}
		case 169:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_DOLLAR_OPEN_CURLY_BRACES
				lex.call(551, 589)
				goto _out
			}
		case 171:
			{
				(lex.p) = (lex.te) - 1

				lex.setTokenPosition(tkn)
				tok = token.T_ENCAPSED_AND_WHITESPACE

				if len(lex.data) > lex.p+1 && lex.data[lex.p+1] != '$' && lex.data[lex.p+1] != '{' {
					lex.cs = 570
				}
				{
					(lex.p)++
					goto _out
				}
			}
		}

		goto _again
	tr827:
		lex.cs = 551
		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:444
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.setTokenPosition(tkn)
			tok = token.T_ENCAPSED_AND_WHITESPACE

			if len(lex.data) > lex.p+1 && lex.data[lex.p+1] != '$' && lex.data[lex.p+1] != '{' {
				lex.cs = 570
			}
			{
				(lex.p)++
				goto _out
			}
		}
		goto _again
	tr831:
		lex.cs = 551
		// line internal/php8/scanner.rl:444
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.setTokenPosition(tkn)
			tok = token.T_ENCAPSED_AND_WHITESPACE

			if len(lex.data) > lex.p+1 && lex.data[lex.p+1] != '$' && lex.data[lex.p+1] != '{' {
				lex.cs = 570
			}
			{
				(lex.p)++
				goto _out
			}
		}
		goto _again
	st551:
		// line NONE:1
		lex.ts = 0

		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof551
		}
	st_case_551:
		// line NONE:1
		lex.ts = (lex.p)

		// line internal/php8/scanner.go:22314
		_widec = int16(lex.data[(lex.p)])
		switch {
		case lex.data[(lex.p)] < 11:
			switch {
			case lex.data[(lex.p)] > 9:
				if 10 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 10 {
					_widec = 1280 + (int16(lex.data[(lex.p)]) - 0)
					if lex.isNotHeredocEnd(lex.p) && lex.isNotStringVar() {
						_widec += 256
					}
				}
			default:
				_widec = 1280 + (int16(lex.data[(lex.p)]) - 0)
				if lex.isNotHeredocEnd(lex.p) && lex.isNotStringVar() {
					_widec += 256
				}
			}
		case lex.data[(lex.p)] > 12:
			switch {
			case lex.data[(lex.p)] > 13:
				if 14 <= lex.data[(lex.p)] {
					_widec = 1280 + (int16(lex.data[(lex.p)]) - 0)
					if lex.isNotHeredocEnd(lex.p) && lex.isNotStringVar() {
						_widec += 256
					}
				}
			case lex.data[(lex.p)] >= 13:
				_widec = 1280 + (int16(lex.data[(lex.p)]) - 0)
				if lex.isNotHeredocEnd(lex.p) && lex.isNotStringVar() {
					_widec += 256
				}
			}
		default:
			_widec = 1280 + (int16(lex.data[(lex.p)]) - 0)
			if lex.isNotHeredocEnd(lex.p) && lex.isNotStringVar() {
				_widec += 256
			}
		}
		switch _widec {
		case 1316:
			goto st552
		case 1403:
			goto st141
		case 1546:
			goto tr820
		case 1549:
			goto tr821
		case 1572:
			goto st556
		case 1659:
			goto st557
		}
		if 1536 <= _widec && _widec <= 1791 {
			goto tr819
		}
		goto st0
	st552:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof552
		}
	st_case_552:
		if lex.data[(lex.p)] == 123 {
			goto tr825
		}
		goto tr824
	st141:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof141
		}
	st_case_141:
		if lex.data[(lex.p)] == 36 {
			goto tr216
		}
		goto st0
	tr819:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:444
		lex.act = 171
		goto st553
	tr828:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:444
		lex.act = 171
		goto st553
	tr832:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:442
		lex.act = 169
		goto st553
	tr833:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:441
		lex.act = 168
		goto st553
	st553:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof553
		}
	st_case_553:
		// line internal/php8/scanner.go:22424
		_widec = int16(lex.data[(lex.p)])
		switch {
		case lex.data[(lex.p)] < 11:
			switch {
			case lex.data[(lex.p)] > 9:
				if 10 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 10 {
					_widec = 1280 + (int16(lex.data[(lex.p)]) - 0)
					if lex.isNotHeredocEnd(lex.p) && lex.isNotStringVar() {
						_widec += 256
					}
				}
			default:
				_widec = 1280 + (int16(lex.data[(lex.p)]) - 0)
				if lex.isNotHeredocEnd(lex.p) && lex.isNotStringVar() {
					_widec += 256
				}
			}
		case lex.data[(lex.p)] > 12:
			switch {
			case lex.data[(lex.p)] > 13:
				if 14 <= lex.data[(lex.p)] {
					_widec = 1280 + (int16(lex.data[(lex.p)]) - 0)
					if lex.isNotHeredocEnd(lex.p) && lex.isNotStringVar() {
						_widec += 256
					}
				}
			case lex.data[(lex.p)] >= 13:
				_widec = 1280 + (int16(lex.data[(lex.p)]) - 0)
				if lex.isNotHeredocEnd(lex.p) && lex.isNotStringVar() {
					_widec += 256
				}
			}
		default:
			_widec = 1280 + (int16(lex.data[(lex.p)]) - 0)
			if lex.isNotHeredocEnd(lex.p) && lex.isNotStringVar() {
				_widec += 256
			}
		}
		switch _widec {
		case 1546:
			goto tr820
		case 1549:
			goto tr821
		}
		if 1536 <= _widec && _widec <= 1791 {
			goto tr819
		}
		goto tr826
	tr820:
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st554
	tr829:
		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st554
	st554:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof554
		}
	st_case_554:
		// line internal/php8/scanner.go:22504
		_widec = int16(lex.data[(lex.p)])
		switch {
		case lex.data[(lex.p)] < 11:
			switch {
			case lex.data[(lex.p)] > 9:
				if 10 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 10 {
					_widec = 1280 + (int16(lex.data[(lex.p)]) - 0)
					if lex.isNotHeredocEnd(lex.p) && lex.isNotStringVar() {
						_widec += 256
					}
				}
			default:
				_widec = 1280 + (int16(lex.data[(lex.p)]) - 0)
				if lex.isNotHeredocEnd(lex.p) && lex.isNotStringVar() {
					_widec += 256
				}
			}
		case lex.data[(lex.p)] > 12:
			switch {
			case lex.data[(lex.p)] > 13:
				if 14 <= lex.data[(lex.p)] {
					_widec = 1280 + (int16(lex.data[(lex.p)]) - 0)
					if lex.isNotHeredocEnd(lex.p) && lex.isNotStringVar() {
						_widec += 256
					}
				}
			case lex.data[(lex.p)] >= 13:
				_widec = 1280 + (int16(lex.data[(lex.p)]) - 0)
				if lex.isNotHeredocEnd(lex.p) && lex.isNotStringVar() {
					_widec += 256
				}
			}
		default:
			_widec = 1280 + (int16(lex.data[(lex.p)]) - 0)
			if lex.isNotHeredocEnd(lex.p) && lex.isNotStringVar() {
				_widec += 256
			}
		}
		switch _widec {
		case 1546:
			goto tr829
		case 1549:
			goto tr830
		}
		if 1536 <= _widec && _widec <= 1791 {
			goto tr828
		}
		goto tr827
	tr821:
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st555
	tr830:
		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st555
	st555:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof555
		}
	st_case_555:
		// line internal/php8/scanner.go:22584
		_widec = int16(lex.data[(lex.p)])
		switch {
		case lex.data[(lex.p)] < 11:
			switch {
			case lex.data[(lex.p)] > 9:
				if 10 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 10 {
					_widec = 1280 + (int16(lex.data[(lex.p)]) - 0)
					if lex.isNotHeredocEnd(lex.p) && lex.isNotStringVar() {
						_widec += 256
					}
				}
			default:
				_widec = 1280 + (int16(lex.data[(lex.p)]) - 0)
				if lex.isNotHeredocEnd(lex.p) && lex.isNotStringVar() {
					_widec += 256
				}
			}
		case lex.data[(lex.p)] > 12:
			switch {
			case lex.data[(lex.p)] > 13:
				if 14 <= lex.data[(lex.p)] {
					_widec = 1280 + (int16(lex.data[(lex.p)]) - 0)
					if lex.isNotHeredocEnd(lex.p) && lex.isNotStringVar() {
						_widec += 256
					}
				}
			case lex.data[(lex.p)] >= 13:
				_widec = 1280 + (int16(lex.data[(lex.p)]) - 0)
				if lex.isNotHeredocEnd(lex.p) && lex.isNotStringVar() {
					_widec += 256
				}
			}
		default:
			_widec = 1280 + (int16(lex.data[(lex.p)]) - 0)
			if lex.isNotHeredocEnd(lex.p) && lex.isNotStringVar() {
				_widec += 256
			}
		}
		switch _widec {
		case 1546:
			goto tr820
		case 1549:
			goto tr821
		}
		if 1536 <= _widec && _widec <= 1791 {
			goto tr819
		}
		goto tr831
	st556:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof556
		}
	st_case_556:
		_widec = int16(lex.data[(lex.p)])
		switch {
		case lex.data[(lex.p)] < 11:
			switch {
			case lex.data[(lex.p)] > 9:
				if 10 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 10 {
					_widec = 1280 + (int16(lex.data[(lex.p)]) - 0)
					if lex.isNotHeredocEnd(lex.p) && lex.isNotStringVar() {
						_widec += 256
					}
				}
			default:
				_widec = 1280 + (int16(lex.data[(lex.p)]) - 0)
				if lex.isNotHeredocEnd(lex.p) && lex.isNotStringVar() {
					_widec += 256
				}
			}
		case lex.data[(lex.p)] > 12:
			switch {
			case lex.data[(lex.p)] > 13:
				if 14 <= lex.data[(lex.p)] {
					_widec = 1280 + (int16(lex.data[(lex.p)]) - 0)
					if lex.isNotHeredocEnd(lex.p) && lex.isNotStringVar() {
						_widec += 256
					}
				}
			case lex.data[(lex.p)] >= 13:
				_widec = 1280 + (int16(lex.data[(lex.p)]) - 0)
				if lex.isNotHeredocEnd(lex.p) && lex.isNotStringVar() {
					_widec += 256
				}
			}
		default:
			_widec = 1280 + (int16(lex.data[(lex.p)]) - 0)
			if lex.isNotHeredocEnd(lex.p) && lex.isNotStringVar() {
				_widec += 256
			}
		}
		switch _widec {
		case 1403:
			goto tr825
		case 1546:
			goto tr820
		case 1549:
			goto tr821
		case 1659:
			goto tr832
		}
		if 1536 <= _widec && _widec <= 1791 {
			goto tr819
		}
		goto tr824
	st557:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof557
		}
	st_case_557:
		_widec = int16(lex.data[(lex.p)])
		switch {
		case lex.data[(lex.p)] < 11:
			switch {
			case lex.data[(lex.p)] > 9:
				if 10 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 10 {
					_widec = 1280 + (int16(lex.data[(lex.p)]) - 0)
					if lex.isNotHeredocEnd(lex.p) && lex.isNotStringVar() {
						_widec += 256
					}
				}
			default:
				_widec = 1280 + (int16(lex.data[(lex.p)]) - 0)
				if lex.isNotHeredocEnd(lex.p) && lex.isNotStringVar() {
					_widec += 256
				}
			}
		case lex.data[(lex.p)] > 12:
			switch {
			case lex.data[(lex.p)] > 13:
				if 14 <= lex.data[(lex.p)] {
					_widec = 1280 + (int16(lex.data[(lex.p)]) - 0)
					if lex.isNotHeredocEnd(lex.p) && lex.isNotStringVar() {
						_widec += 256
					}
				}
			case lex.data[(lex.p)] >= 13:
				_widec = 1280 + (int16(lex.data[(lex.p)]) - 0)
				if lex.isNotHeredocEnd(lex.p) && lex.isNotStringVar() {
					_widec += 256
				}
			}
		default:
			_widec = 1280 + (int16(lex.data[(lex.p)]) - 0)
			if lex.isNotHeredocEnd(lex.p) && lex.isNotStringVar() {
				_widec += 256
			}
		}
		switch _widec {
		case 1316:
			goto tr216
		case 1546:
			goto tr820
		case 1549:
			goto tr821
		case 1572:
			goto tr833
		}
		if 1536 <= _widec && _widec <= 1791 {
			goto tr819
		}
		goto tr831
	tr218:
		// line internal/php8/scanner.rl:458
		lex.te = (lex.p) + 1
		{
			lex.ungetCnt(2)
			{
				lex.growCallStack()
				{
					lex.stack[lex.top] = 558
					lex.top++
					goto st572
				}
			}
		}
		goto st558
	tr219:
		// line internal/php8/scanner.rl:457
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_DOLLAR_OPEN_CURLY_BRACES
			lex.call(558, 589)
			goto _out
		}
		goto st558
	tr220:
		// line internal/php8/scanner.rl:456
		lex.te = (lex.p) + 1
		{
			lex.ungetCnt(1)
			lex.setTokenPosition(tkn)
			tok = token.T_CURLY_OPEN
			lex.call(558, 167)
			goto _out
		}
		goto st558
	tr835:
		lex.cs = 558
		// line internal/php8/scanner.rl:459
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.ID(int('`'))
			lex.cs = 167
			{
				(lex.p)++
				goto _out
			}
		}
		goto _again
	tr843:
		lex.cs = 558
		// line NONE:1
		switch lex.act {
		case 172:
			{
				(lex.p) = (lex.te) - 1
				lex.ungetCnt(1)
				lex.setTokenPosition(tkn)
				tok = token.T_CURLY_OPEN
				lex.call(558, 167)
				goto _out
			}
		case 173:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_DOLLAR_OPEN_CURLY_BRACES
				lex.call(558, 589)
				goto _out
			}
		case 174:
			{
				(lex.p) = (lex.te) - 1
				lex.ungetCnt(2)
				{
					lex.growCallStack()
					{
						lex.stack[lex.top] = 558
						lex.top++
						goto st572
					}
				}
			}
		case 175:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.ID(int('`'))
				lex.cs = 167
				{
					(lex.p)++
					goto _out
				}
			}
		case 176:
			{
				(lex.p) = (lex.te) - 1

				lex.setTokenPosition(tkn)
				tok = token.T_ENCAPSED_AND_WHITESPACE
				{
					(lex.p)++
					goto _out
				}
			}
		}

		goto _again
	tr844:
		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:460
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.setTokenPosition(tkn)
			tok = token.T_ENCAPSED_AND_WHITESPACE
			{
				(lex.p)++
				lex.cs = 558
				goto _out
			}
		}
		goto st558
	tr848:
		// line internal/php8/scanner.rl:460
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.setTokenPosition(tkn)
			tok = token.T_ENCAPSED_AND_WHITESPACE
			{
				(lex.p)++
				lex.cs = 558
				goto _out
			}
		}
		goto st558
	st558:
		// line NONE:1
		lex.ts = 0

		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof558
		}
	st_case_558:
		// line NONE:1
		lex.ts = (lex.p)

		// line internal/php8/scanner.go:22827
		_widec = int16(lex.data[(lex.p)])
		switch {
		case lex.data[(lex.p)] < 11:
			switch {
			case lex.data[(lex.p)] > 9:
				if 10 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 10 {
					_widec = 1792 + (int16(lex.data[(lex.p)]) - 0)
					if lex.isNotStringEnd('`') && lex.isNotStringVar() {
						_widec += 256
					}
				}
			default:
				_widec = 1792 + (int16(lex.data[(lex.p)]) - 0)
				if lex.isNotStringEnd('`') && lex.isNotStringVar() {
					_widec += 256
				}
			}
		case lex.data[(lex.p)] > 12:
			switch {
			case lex.data[(lex.p)] > 13:
				if 14 <= lex.data[(lex.p)] {
					_widec = 1792 + (int16(lex.data[(lex.p)]) - 0)
					if lex.isNotStringEnd('`') && lex.isNotStringVar() {
						_widec += 256
					}
				}
			case lex.data[(lex.p)] >= 13:
				_widec = 1792 + (int16(lex.data[(lex.p)]) - 0)
				if lex.isNotStringEnd('`') && lex.isNotStringVar() {
					_widec += 256
				}
			}
		default:
			_widec = 1792 + (int16(lex.data[(lex.p)]) - 0)
			if lex.isNotStringEnd('`') && lex.isNotStringVar() {
				_widec += 256
			}
		}
		switch _widec {
		case 1828:
			goto st142
		case 1888:
			goto tr835
		case 1915:
			goto st143
		case 2058:
			goto tr838
		case 2061:
			goto tr839
		case 2084:
			goto st562
		case 2144:
			goto tr841
		case 2171:
			goto st563
		}
		if 2048 <= _widec && _widec <= 2303 {
			goto tr837
		}
		goto st0
	st142:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof142
		}
	st_case_142:
		switch lex.data[(lex.p)] {
		case 96:
			goto st0
		case 123:
			goto tr219
		}
		switch {
		case lex.data[(lex.p)] < 91:
			if lex.data[(lex.p)] <= 64 {
				goto st0
			}
		case lex.data[(lex.p)] > 94:
			if 124 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
				goto st0
			}
		default:
			goto st0
		}
		goto tr218
	st143:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof143
		}
	st_case_143:
		if lex.data[(lex.p)] == 36 {
			goto tr220
		}
		goto st0
	tr837:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:460
		lex.act = 176
		goto st559
	tr841:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:459
		lex.act = 175
		goto st559
	tr845:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:460
		lex.act = 176
		goto st559
	tr849:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:458
		lex.act = 174
		goto st559
	tr850:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:457
		lex.act = 173
		goto st559
	tr851:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:456
		lex.act = 172
		goto st559
	st559:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof559
		}
	st_case_559:
		// line internal/php8/scanner.go:22970
		_widec = int16(lex.data[(lex.p)])
		switch {
		case lex.data[(lex.p)] < 11:
			switch {
			case lex.data[(lex.p)] > 9:
				if 10 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 10 {
					_widec = 1792 + (int16(lex.data[(lex.p)]) - 0)
					if lex.isNotStringEnd('`') && lex.isNotStringVar() {
						_widec += 256
					}
				}
			default:
				_widec = 1792 + (int16(lex.data[(lex.p)]) - 0)
				if lex.isNotStringEnd('`') && lex.isNotStringVar() {
					_widec += 256
				}
			}
		case lex.data[(lex.p)] > 12:
			switch {
			case lex.data[(lex.p)] > 13:
				if 14 <= lex.data[(lex.p)] {
					_widec = 1792 + (int16(lex.data[(lex.p)]) - 0)
					if lex.isNotStringEnd('`') && lex.isNotStringVar() {
						_widec += 256
					}
				}
			case lex.data[(lex.p)] >= 13:
				_widec = 1792 + (int16(lex.data[(lex.p)]) - 0)
				if lex.isNotStringEnd('`') && lex.isNotStringVar() {
					_widec += 256
				}
			}
		default:
			_widec = 1792 + (int16(lex.data[(lex.p)]) - 0)
			if lex.isNotStringEnd('`') && lex.isNotStringVar() {
				_widec += 256
			}
		}
		switch _widec {
		case 2058:
			goto tr838
		case 2061:
			goto tr839
		}
		if 2048 <= _widec && _widec <= 2303 {
			goto tr837
		}
		goto tr843
	tr838:
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st560
	tr846:
		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st560
	st560:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof560
		}
	st_case_560:
		// line internal/php8/scanner.go:23050
		_widec = int16(lex.data[(lex.p)])
		switch {
		case lex.data[(lex.p)] < 11:
			switch {
			case lex.data[(lex.p)] > 9:
				if 10 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 10 {
					_widec = 1792 + (int16(lex.data[(lex.p)]) - 0)
					if lex.isNotStringEnd('`') && lex.isNotStringVar() {
						_widec += 256
					}
				}
			default:
				_widec = 1792 + (int16(lex.data[(lex.p)]) - 0)
				if lex.isNotStringEnd('`') && lex.isNotStringVar() {
					_widec += 256
				}
			}
		case lex.data[(lex.p)] > 12:
			switch {
			case lex.data[(lex.p)] > 13:
				if 14 <= lex.data[(lex.p)] {
					_widec = 1792 + (int16(lex.data[(lex.p)]) - 0)
					if lex.isNotStringEnd('`') && lex.isNotStringVar() {
						_widec += 256
					}
				}
			case lex.data[(lex.p)] >= 13:
				_widec = 1792 + (int16(lex.data[(lex.p)]) - 0)
				if lex.isNotStringEnd('`') && lex.isNotStringVar() {
					_widec += 256
				}
			}
		default:
			_widec = 1792 + (int16(lex.data[(lex.p)]) - 0)
			if lex.isNotStringEnd('`') && lex.isNotStringVar() {
				_widec += 256
			}
		}
		switch _widec {
		case 2058:
			goto tr846
		case 2061:
			goto tr847
		}
		if 2048 <= _widec && _widec <= 2303 {
			goto tr845
		}
		goto tr844
	tr839:
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st561
	tr847:
		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st561
	st561:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof561
		}
	st_case_561:
		// line internal/php8/scanner.go:23130
		_widec = int16(lex.data[(lex.p)])
		switch {
		case lex.data[(lex.p)] < 11:
			switch {
			case lex.data[(lex.p)] > 9:
				if 10 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 10 {
					_widec = 1792 + (int16(lex.data[(lex.p)]) - 0)
					if lex.isNotStringEnd('`') && lex.isNotStringVar() {
						_widec += 256
					}
				}
			default:
				_widec = 1792 + (int16(lex.data[(lex.p)]) - 0)
				if lex.isNotStringEnd('`') && lex.isNotStringVar() {
					_widec += 256
				}
			}
		case lex.data[(lex.p)] > 12:
			switch {
			case lex.data[(lex.p)] > 13:
				if 14 <= lex.data[(lex.p)] {
					_widec = 1792 + (int16(lex.data[(lex.p)]) - 0)
					if lex.isNotStringEnd('`') && lex.isNotStringVar() {
						_widec += 256
					}
				}
			case lex.data[(lex.p)] >= 13:
				_widec = 1792 + (int16(lex.data[(lex.p)]) - 0)
				if lex.isNotStringEnd('`') && lex.isNotStringVar() {
					_widec += 256
				}
			}
		default:
			_widec = 1792 + (int16(lex.data[(lex.p)]) - 0)
			if lex.isNotStringEnd('`') && lex.isNotStringVar() {
				_widec += 256
			}
		}
		switch _widec {
		case 2058:
			goto tr838
		case 2061:
			goto tr839
		}
		if 2048 <= _widec && _widec <= 2303 {
			goto tr837
		}
		goto tr848
	st562:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof562
		}
	st_case_562:
		_widec = int16(lex.data[(lex.p)])
		switch {
		case lex.data[(lex.p)] < 11:
			switch {
			case lex.data[(lex.p)] > 9:
				if 10 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 10 {
					_widec = 1792 + (int16(lex.data[(lex.p)]) - 0)
					if lex.isNotStringEnd('`') && lex.isNotStringVar() {
						_widec += 256
					}
				}
			default:
				_widec = 1792 + (int16(lex.data[(lex.p)]) - 0)
				if lex.isNotStringEnd('`') && lex.isNotStringVar() {
					_widec += 256
				}
			}
		case lex.data[(lex.p)] > 12:
			switch {
			case lex.data[(lex.p)] > 13:
				if 14 <= lex.data[(lex.p)] {
					_widec = 1792 + (int16(lex.data[(lex.p)]) - 0)
					if lex.isNotStringEnd('`') && lex.isNotStringVar() {
						_widec += 256
					}
				}
			case lex.data[(lex.p)] >= 13:
				_widec = 1792 + (int16(lex.data[(lex.p)]) - 0)
				if lex.isNotStringEnd('`') && lex.isNotStringVar() {
					_widec += 256
				}
			}
		default:
			_widec = 1792 + (int16(lex.data[(lex.p)]) - 0)
			if lex.isNotStringEnd('`') && lex.isNotStringVar() {
				_widec += 256
			}
		}
		switch _widec {
		case 1887:
			goto tr218
		case 1915:
			goto tr219
		case 2058:
			goto tr838
		case 2061:
			goto tr839
		case 2143:
			goto tr849
		case 2171:
			goto tr850
		}
		switch {
		case _widec < 2113:
			switch {
			case _widec < 1889:
				if 1857 <= _widec && _widec <= 1882 {
					goto tr218
				}
			case _widec > 1914:
				switch {
				case _widec > 2047:
					if 2048 <= _widec && _widec <= 2112 {
						goto tr837
					}
				case _widec >= 1920:
					goto tr218
				}
			default:
				goto tr218
			}
		case _widec > 2138:
			switch {
			case _widec < 2145:
				if 2139 <= _widec && _widec <= 2144 {
					goto tr837
				}
			case _widec > 2170:
				switch {
				case _widec > 2175:
					if 2176 <= _widec && _widec <= 2303 {
						goto tr849
					}
				case _widec >= 2172:
					goto tr837
				}
			default:
				goto tr849
			}
		default:
			goto tr849
		}
		goto tr848
	st563:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof563
		}
	st_case_563:
		_widec = int16(lex.data[(lex.p)])
		switch {
		case lex.data[(lex.p)] < 11:
			switch {
			case lex.data[(lex.p)] > 9:
				if 10 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 10 {
					_widec = 1792 + (int16(lex.data[(lex.p)]) - 0)
					if lex.isNotStringEnd('`') && lex.isNotStringVar() {
						_widec += 256
					}
				}
			default:
				_widec = 1792 + (int16(lex.data[(lex.p)]) - 0)
				if lex.isNotStringEnd('`') && lex.isNotStringVar() {
					_widec += 256
				}
			}
		case lex.data[(lex.p)] > 12:
			switch {
			case lex.data[(lex.p)] > 13:
				if 14 <= lex.data[(lex.p)] {
					_widec = 1792 + (int16(lex.data[(lex.p)]) - 0)
					if lex.isNotStringEnd('`') && lex.isNotStringVar() {
						_widec += 256
					}
				}
			case lex.data[(lex.p)] >= 13:
				_widec = 1792 + (int16(lex.data[(lex.p)]) - 0)
				if lex.isNotStringEnd('`') && lex.isNotStringVar() {
					_widec += 256
				}
			}
		default:
			_widec = 1792 + (int16(lex.data[(lex.p)]) - 0)
			if lex.isNotStringEnd('`') && lex.isNotStringVar() {
				_widec += 256
			}
		}
		switch _widec {
		case 1828:
			goto tr220
		case 2058:
			goto tr838
		case 2061:
			goto tr839
		case 2084:
			goto tr851
		}
		if 2048 <= _widec && _widec <= 2303 {
			goto tr837
		}
		goto tr848
	tr221:
		// line internal/php8/scanner.rl:470
		lex.te = (lex.p) + 1
		{
			lex.ungetCnt(2)
			{
				lex.growCallStack()
				{
					lex.stack[lex.top] = 564
					lex.top++
					goto st572
				}
			}
		}
		goto st564
	tr222:
		// line internal/php8/scanner.rl:469
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_DOLLAR_OPEN_CURLY_BRACES
			lex.call(564, 589)
			goto _out
		}
		goto st564
	tr223:
		// line internal/php8/scanner.rl:468
		lex.te = (lex.p) + 1
		{
			lex.ungetCnt(1)
			lex.setTokenPosition(tkn)
			tok = token.T_CURLY_OPEN
			lex.call(564, 167)
			goto _out
		}
		goto st564
	tr852:
		lex.cs = 564
		// line internal/php8/scanner.rl:471
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.ID(int('"'))
			lex.cs = 167
			{
				(lex.p)++
				goto _out
			}
		}
		goto _again
	tr861:
		lex.cs = 564
		// line NONE:1
		switch lex.act {
		case 177:
			{
				(lex.p) = (lex.te) - 1
				lex.ungetCnt(1)
				lex.setTokenPosition(tkn)
				tok = token.T_CURLY_OPEN
				lex.call(564, 167)
				goto _out
			}
		case 178:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.T_DOLLAR_OPEN_CURLY_BRACES
				lex.call(564, 589)
				goto _out
			}
		case 179:
			{
				(lex.p) = (lex.te) - 1
				lex.ungetCnt(2)
				{
					lex.growCallStack()
					{
						lex.stack[lex.top] = 564
						lex.top++
						goto st572
					}
				}
			}
		case 180:
			{
				(lex.p) = (lex.te) - 1
				lex.setTokenPosition(tkn)
				tok = token.ID(int('"'))
				lex.cs = 167
				{
					(lex.p)++
					goto _out
				}
			}
		case 181:
			{
				(lex.p) = (lex.te) - 1

				lex.setTokenPosition(tkn)
				tok = token.T_ENCAPSED_AND_WHITESPACE
				{
					(lex.p)++
					goto _out
				}
			}
		}

		goto _again
	tr862:
		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:472
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.setTokenPosition(tkn)
			tok = token.T_ENCAPSED_AND_WHITESPACE
			{
				(lex.p)++
				lex.cs = 564
				goto _out
			}
		}
		goto st564
	tr866:
		// line internal/php8/scanner.rl:472
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.setTokenPosition(tkn)
			tok = token.T_ENCAPSED_AND_WHITESPACE
			{
				(lex.p)++
				lex.cs = 564
				goto _out
			}
		}
		goto st564
	st564:
		// line NONE:1
		lex.ts = 0

		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof564
		}
	st_case_564:
		// line NONE:1
		lex.ts = (lex.p)

		// line internal/php8/scanner.go:23414
		_widec = int16(lex.data[(lex.p)])
		switch {
		case lex.data[(lex.p)] < 11:
			switch {
			case lex.data[(lex.p)] > 9:
				if 10 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 10 {
					_widec = 2304 + (int16(lex.data[(lex.p)]) - 0)
					if lex.isNotStringEnd('"') && lex.isNotStringVar() {
						_widec += 256
					}
				}
			default:
				_widec = 2304 + (int16(lex.data[(lex.p)]) - 0)
				if lex.isNotStringEnd('"') && lex.isNotStringVar() {
					_widec += 256
				}
			}
		case lex.data[(lex.p)] > 12:
			switch {
			case lex.data[(lex.p)] > 13:
				if 14 <= lex.data[(lex.p)] {
					_widec = 2304 + (int16(lex.data[(lex.p)]) - 0)
					if lex.isNotStringEnd('"') && lex.isNotStringVar() {
						_widec += 256
					}
				}
			case lex.data[(lex.p)] >= 13:
				_widec = 2304 + (int16(lex.data[(lex.p)]) - 0)
				if lex.isNotStringEnd('"') && lex.isNotStringVar() {
					_widec += 256
				}
			}
		default:
			_widec = 2304 + (int16(lex.data[(lex.p)]) - 0)
			if lex.isNotStringEnd('"') && lex.isNotStringVar() {
				_widec += 256
			}
		}
		switch _widec {
		case 2338:
			goto tr852
		case 2340:
			goto st144
		case 2427:
			goto st145
		case 2570:
			goto tr856
		case 2573:
			goto tr857
		case 2594:
			goto tr858
		case 2596:
			goto st568
		case 2683:
			goto st569
		}
		if 2560 <= _widec && _widec <= 2815 {
			goto tr855
		}
		goto st0
	st144:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof144
		}
	st_case_144:
		switch lex.data[(lex.p)] {
		case 96:
			goto st0
		case 123:
			goto tr222
		}
		switch {
		case lex.data[(lex.p)] < 91:
			if lex.data[(lex.p)] <= 64 {
				goto st0
			}
		case lex.data[(lex.p)] > 94:
			if 124 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
				goto st0
			}
		default:
			goto st0
		}
		goto tr221
	st145:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof145
		}
	st_case_145:
		if lex.data[(lex.p)] == 36 {
			goto tr223
		}
		goto st0
	tr855:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:472
		lex.act = 181
		goto st565
	tr858:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:471
		lex.act = 180
		goto st565
	tr863:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:472
		lex.act = 181
		goto st565
	tr867:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:470
		lex.act = 179
		goto st565
	tr868:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:469
		lex.act = 178
		goto st565
	tr869:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:468
		lex.act = 177
		goto st565
	st565:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof565
		}
	st_case_565:
		// line internal/php8/scanner.go:23557
		_widec = int16(lex.data[(lex.p)])
		switch {
		case lex.data[(lex.p)] < 11:
			switch {
			case lex.data[(lex.p)] > 9:
				if 10 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 10 {
					_widec = 2304 + (int16(lex.data[(lex.p)]) - 0)
					if lex.isNotStringEnd('"') && lex.isNotStringVar() {
						_widec += 256
					}
				}
			default:
				_widec = 2304 + (int16(lex.data[(lex.p)]) - 0)
				if lex.isNotStringEnd('"') && lex.isNotStringVar() {
					_widec += 256
				}
			}
		case lex.data[(lex.p)] > 12:
			switch {
			case lex.data[(lex.p)] > 13:
				if 14 <= lex.data[(lex.p)] {
					_widec = 2304 + (int16(lex.data[(lex.p)]) - 0)
					if lex.isNotStringEnd('"') && lex.isNotStringVar() {
						_widec += 256
					}
				}
			case lex.data[(lex.p)] >= 13:
				_widec = 2304 + (int16(lex.data[(lex.p)]) - 0)
				if lex.isNotStringEnd('"') && lex.isNotStringVar() {
					_widec += 256
				}
			}
		default:
			_widec = 2304 + (int16(lex.data[(lex.p)]) - 0)
			if lex.isNotStringEnd('"') && lex.isNotStringVar() {
				_widec += 256
			}
		}
		switch _widec {
		case 2570:
			goto tr856
		case 2573:
			goto tr857
		}
		if 2560 <= _widec && _widec <= 2815 {
			goto tr855
		}
		goto tr861
	tr856:
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st566
	tr864:
		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st566
	st566:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof566
		}
	st_case_566:
		// line internal/php8/scanner.go:23637
		_widec = int16(lex.data[(lex.p)])
		switch {
		case lex.data[(lex.p)] < 11:
			switch {
			case lex.data[(lex.p)] > 9:
				if 10 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 10 {
					_widec = 2304 + (int16(lex.data[(lex.p)]) - 0)
					if lex.isNotStringEnd('"') && lex.isNotStringVar() {
						_widec += 256
					}
				}
			default:
				_widec = 2304 + (int16(lex.data[(lex.p)]) - 0)
				if lex.isNotStringEnd('"') && lex.isNotStringVar() {
					_widec += 256
				}
			}
		case lex.data[(lex.p)] > 12:
			switch {
			case lex.data[(lex.p)] > 13:
				if 14 <= lex.data[(lex.p)] {
					_widec = 2304 + (int16(lex.data[(lex.p)]) - 0)
					if lex.isNotStringEnd('"') && lex.isNotStringVar() {
						_widec += 256
					}
				}
			case lex.data[(lex.p)] >= 13:
				_widec = 2304 + (int16(lex.data[(lex.p)]) - 0)
				if lex.isNotStringEnd('"') && lex.isNotStringVar() {
					_widec += 256
				}
			}
		default:
			_widec = 2304 + (int16(lex.data[(lex.p)]) - 0)
			if lex.isNotStringEnd('"') && lex.isNotStringVar() {
				_widec += 256
			}
		}
		switch _widec {
		case 2570:
			goto tr864
		case 2573:
			goto tr865
		}
		if 2560 <= _widec && _widec <= 2815 {
			goto tr863
		}
		goto tr862
	tr857:
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st567
	tr865:
		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st567
	st567:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof567
		}
	st_case_567:
		// line internal/php8/scanner.go:23717
		_widec = int16(lex.data[(lex.p)])
		switch {
		case lex.data[(lex.p)] < 11:
			switch {
			case lex.data[(lex.p)] > 9:
				if 10 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 10 {
					_widec = 2304 + (int16(lex.data[(lex.p)]) - 0)
					if lex.isNotStringEnd('"') && lex.isNotStringVar() {
						_widec += 256
					}
				}
			default:
				_widec = 2304 + (int16(lex.data[(lex.p)]) - 0)
				if lex.isNotStringEnd('"') && lex.isNotStringVar() {
					_widec += 256
				}
			}
		case lex.data[(lex.p)] > 12:
			switch {
			case lex.data[(lex.p)] > 13:
				if 14 <= lex.data[(lex.p)] {
					_widec = 2304 + (int16(lex.data[(lex.p)]) - 0)
					if lex.isNotStringEnd('"') && lex.isNotStringVar() {
						_widec += 256
					}
				}
			case lex.data[(lex.p)] >= 13:
				_widec = 2304 + (int16(lex.data[(lex.p)]) - 0)
				if lex.isNotStringEnd('"') && lex.isNotStringVar() {
					_widec += 256
				}
			}
		default:
			_widec = 2304 + (int16(lex.data[(lex.p)]) - 0)
			if lex.isNotStringEnd('"') && lex.isNotStringVar() {
				_widec += 256
			}
		}
		switch _widec {
		case 2570:
			goto tr856
		case 2573:
			goto tr857
		}
		if 2560 <= _widec && _widec <= 2815 {
			goto tr855
		}
		goto tr866
	st568:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof568
		}
	st_case_568:
		_widec = int16(lex.data[(lex.p)])
		switch {
		case lex.data[(lex.p)] < 11:
			switch {
			case lex.data[(lex.p)] > 9:
				if 10 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 10 {
					_widec = 2304 + (int16(lex.data[(lex.p)]) - 0)
					if lex.isNotStringEnd('"') && lex.isNotStringVar() {
						_widec += 256
					}
				}
			default:
				_widec = 2304 + (int16(lex.data[(lex.p)]) - 0)
				if lex.isNotStringEnd('"') && lex.isNotStringVar() {
					_widec += 256
				}
			}
		case lex.data[(lex.p)] > 12:
			switch {
			case lex.data[(lex.p)] > 13:
				if 14 <= lex.data[(lex.p)] {
					_widec = 2304 + (int16(lex.data[(lex.p)]) - 0)
					if lex.isNotStringEnd('"') && lex.isNotStringVar() {
						_widec += 256
					}
				}
			case lex.data[(lex.p)] >= 13:
				_widec = 2304 + (int16(lex.data[(lex.p)]) - 0)
				if lex.isNotStringEnd('"') && lex.isNotStringVar() {
					_widec += 256
				}
			}
		default:
			_widec = 2304 + (int16(lex.data[(lex.p)]) - 0)
			if lex.isNotStringEnd('"') && lex.isNotStringVar() {
				_widec += 256
			}
		}
		switch _widec {
		case 2399:
			goto tr221
		case 2427:
			goto tr222
		case 2570:
			goto tr856
		case 2573:
			goto tr857
		case 2655:
			goto tr867
		case 2683:
			goto tr868
		}
		switch {
		case _widec < 2625:
			switch {
			case _widec < 2401:
				if 2369 <= _widec && _widec <= 2394 {
					goto tr221
				}
			case _widec > 2426:
				switch {
				case _widec > 2559:
					if 2560 <= _widec && _widec <= 2624 {
						goto tr855
					}
				case _widec >= 2432:
					goto tr221
				}
			default:
				goto tr221
			}
		case _widec > 2650:
			switch {
			case _widec < 2657:
				if 2651 <= _widec && _widec <= 2656 {
					goto tr855
				}
			case _widec > 2682:
				switch {
				case _widec > 2687:
					if 2688 <= _widec && _widec <= 2815 {
						goto tr867
					}
				case _widec >= 2684:
					goto tr855
				}
			default:
				goto tr867
			}
		default:
			goto tr867
		}
		goto tr866
	st569:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof569
		}
	st_case_569:
		_widec = int16(lex.data[(lex.p)])
		switch {
		case lex.data[(lex.p)] < 11:
			switch {
			case lex.data[(lex.p)] > 9:
				if 10 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 10 {
					_widec = 2304 + (int16(lex.data[(lex.p)]) - 0)
					if lex.isNotStringEnd('"') && lex.isNotStringVar() {
						_widec += 256
					}
				}
			default:
				_widec = 2304 + (int16(lex.data[(lex.p)]) - 0)
				if lex.isNotStringEnd('"') && lex.isNotStringVar() {
					_widec += 256
				}
			}
		case lex.data[(lex.p)] > 12:
			switch {
			case lex.data[(lex.p)] > 13:
				if 14 <= lex.data[(lex.p)] {
					_widec = 2304 + (int16(lex.data[(lex.p)]) - 0)
					if lex.isNotStringEnd('"') && lex.isNotStringVar() {
						_widec += 256
					}
				}
			case lex.data[(lex.p)] >= 13:
				_widec = 2304 + (int16(lex.data[(lex.p)]) - 0)
				if lex.isNotStringEnd('"') && lex.isNotStringVar() {
					_widec += 256
				}
			}
		default:
			_widec = 2304 + (int16(lex.data[(lex.p)]) - 0)
			if lex.isNotStringEnd('"') && lex.isNotStringVar() {
				_widec += 256
			}
		}
		switch _widec {
		case 2340:
			goto tr223
		case 2570:
			goto tr856
		case 2573:
			goto tr857
		case 2596:
			goto tr869
		}
		if 2560 <= _widec && _widec <= 2815 {
			goto tr855
		}
		goto tr866
	tr871:
		lex.cs = 570
		// line internal/php8/scanner.rl:480
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.setTokenPosition(tkn)
			tok = token.T_END_HEREDOC
			lex.cs = 167
			{
				(lex.p)++
				goto _out
			}
		}
		goto _again
	st570:
		// line NONE:1
		lex.ts = 0

		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof570
		}
	st_case_570:
		// line NONE:1
		lex.ts = (lex.p)

		// line internal/php8/scanner.go:23944
		if lex.data[(lex.p)] == 96 {
			goto st0
		}
		switch {
		case lex.data[(lex.p)] < 91:
			if lex.data[(lex.p)] <= 64 {
				goto st0
			}
		case lex.data[(lex.p)] > 94:
			if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
				goto st0
			}
		default:
			goto st0
		}
		goto st571
	st571:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof571
		}
	st_case_571:
		if lex.data[(lex.p)] == 96 {
			goto tr871
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr871
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr871
				}
			case lex.data[(lex.p)] >= 91:
				goto tr871
			}
		default:
			goto tr871
		}
		goto st571
	tr224:
		// line internal/php8/scanner.rl:500
		(lex.p) = (lex.te) - 1
		{
			lex.ungetCnt(1)
			{
				lex.top--
				lex.cs = lex.stack[lex.top]
				goto _again
			}
		}
		goto st572
	tr225:
		// line internal/php8/scanner.rl:496
		lex.te = (lex.p) + 1
		{
			lex.ungetCnt(1)
			lex.setTokenPosition(tkn)
			tok = token.T_OBJECT_OPERATOR
			{
				(lex.p)++
				lex.cs = 572
				goto _out
			}
		}
		goto st572
	tr227:
		// line internal/php8/scanner.rl:497
		lex.te = (lex.p) + 1
		{
			lex.ungetCnt(1)
			lex.setTokenPosition(tkn)
			tok = token.T_NULLSAFE_OBJECT_OPERATOR
			{
				(lex.p)++
				lex.cs = 572
				goto _out
			}
		}
		goto st572
	tr872:
		// line internal/php8/scanner.rl:500
		lex.te = (lex.p) + 1
		{
			lex.ungetCnt(1)
			{
				lex.top--
				lex.cs = lex.stack[lex.top]
				goto _again
			}
		}
		goto st572
	tr877:
		// line internal/php8/scanner.rl:499
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.ID(int('['))
			lex.call(572, 578)
			goto _out
		}
		goto st572
	tr878:
		// line internal/php8/scanner.rl:500
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.ungetCnt(1)
			{
				lex.top--
				lex.cs = lex.stack[lex.top]
				goto _again
			}
		}
		goto st572
	tr880:
		// line internal/php8/scanner.rl:495
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.setTokenPosition(tkn)
			tok = token.T_VARIABLE
			{
				(lex.p)++
				lex.cs = 572
				goto _out
			}
		}
		goto st572
	tr883:
		// line internal/php8/scanner.rl:498
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.setTokenPosition(tkn)
			tok = token.T_STRING
			{
				(lex.p)++
				lex.cs = 572
				goto _out
			}
		}
		goto st572
	st572:
		// line NONE:1
		lex.ts = 0

		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof572
		}
	st_case_572:
		// line NONE:1
		lex.ts = (lex.p)

		// line internal/php8/scanner.go:24041
		switch lex.data[(lex.p)] {
		case 36:
			goto st573
		case 45:
			goto tr874
		case 63:
			goto tr875
		case 91:
			goto tr877
		case 96:
			goto tr872
		}
		switch {
		case lex.data[(lex.p)] < 92:
			if lex.data[(lex.p)] <= 64 {
				goto tr872
			}
		case lex.data[(lex.p)] > 94:
			if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
				goto tr872
			}
		default:
			goto tr872
		}
		goto st577
	st573:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof573
		}
	st_case_573:
		if lex.data[(lex.p)] == 96 {
			goto tr878
		}
		switch {
		case lex.data[(lex.p)] < 91:
			if lex.data[(lex.p)] <= 64 {
				goto tr878
			}
		case lex.data[(lex.p)] > 94:
			if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
				goto tr878
			}
		default:
			goto tr878
		}
		goto st574
	st574:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof574
		}
	st_case_574:
		if lex.data[(lex.p)] == 96 {
			goto tr880
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr880
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr880
				}
			case lex.data[(lex.p)] >= 91:
				goto tr880
			}
		default:
			goto tr880
		}
		goto st574
	tr874:
		// line NONE:1
		lex.te = (lex.p) + 1

		goto st575
	st575:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof575
		}
	st_case_575:
		// line internal/php8/scanner.go:24124
		if lex.data[(lex.p)] == 62 {
			goto st146
		}
		goto tr878
	st146:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof146
		}
	st_case_146:
		if lex.data[(lex.p)] == 96 {
			goto tr224
		}
		switch {
		case lex.data[(lex.p)] < 91:
			if lex.data[(lex.p)] <= 64 {
				goto tr224
			}
		case lex.data[(lex.p)] > 94:
			if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
				goto tr224
			}
		default:
			goto tr224
		}
		goto tr225
	tr875:
		// line NONE:1
		lex.te = (lex.p) + 1

		goto st576
	st576:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof576
		}
	st_case_576:
		// line internal/php8/scanner.go:24160
		if lex.data[(lex.p)] == 45 {
			goto st147
		}
		goto tr878
	st147:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof147
		}
	st_case_147:
		if lex.data[(lex.p)] == 62 {
			goto st148
		}
		goto tr224
	st148:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof148
		}
	st_case_148:
		if lex.data[(lex.p)] == 96 {
			goto tr224
		}
		switch {
		case lex.data[(lex.p)] < 91:
			if lex.data[(lex.p)] <= 64 {
				goto tr224
			}
		case lex.data[(lex.p)] > 94:
			if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
				goto tr224
			}
		default:
			goto tr224
		}
		goto tr227
	st577:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof577
		}
	st_case_577:
		if lex.data[(lex.p)] == 96 {
			goto tr883
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr883
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr883
				}
			case lex.data[(lex.p)] >= 91:
				goto tr883
			}
		default:
			goto tr883
		}
		goto st577
	tr228:
		// line internal/php8/scanner.rl:504
		(lex.p) = (lex.te) - 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_NUM_STRING
			{
				(lex.p)++
				lex.cs = 578
				goto _out
			}
		}
		goto st578
	tr884:
		// line internal/php8/scanner.rl:510
		lex.te = (lex.p) + 1
		{
			c := lex.data[lex.p]
			lex.error(fmt.Sprintf("WARNING: Unexpected character in input: '%c' (ASCII=%d)", c, c))
		}
		goto st578
	tr885:
		// line internal/php8/scanner.rl:507
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.T_ENCAPSED_AND_WHITESPACE
			lex.ret(2)
			goto _out
		}
		goto st578
	tr888:
		// line internal/php8/scanner.rl:508
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.ID(int(lex.data[lex.ts]))
			{
				(lex.p)++
				lex.cs = 578
				goto _out
			}
		}
		goto st578
	tr892:
		// line internal/php8/scanner.rl:509
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.ID(int(']'))
			lex.ret(2)
			goto _out
		}
		goto st578
	tr893:
		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:507
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.setTokenPosition(tkn)
			tok = token.T_ENCAPSED_AND_WHITESPACE
			lex.ret(2)
			goto _out
		}
		goto st578
	tr894:
		// line internal/php8/scanner.rl:510
		lex.te = (lex.p)
		(lex.p)--
		{
			c := lex.data[lex.p]
			lex.error(fmt.Sprintf("WARNING: Unexpected character in input: '%c' (ASCII=%d)", c, c))
		}
		goto st578
	tr895:
		// line internal/php8/scanner.rl:508
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.setTokenPosition(tkn)
			tok = token.ID(int(lex.data[lex.ts]))
			{
				(lex.p)++
				lex.cs = 578
				goto _out
			}
		}
		goto st578
	tr897:
		// line internal/php8/scanner.rl:505
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.setTokenPosition(tkn)
			tok = token.T_VARIABLE
			{
				(lex.p)++
				lex.cs = 578
				goto _out
			}
		}
		goto st578
	tr898:
		// line internal/php8/scanner.rl:504
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.setTokenPosition(tkn)
			tok = token.T_NUM_STRING
			{
				(lex.p)++
				lex.cs = 578
				goto _out
			}
		}
		goto st578
	tr903:
		// line internal/php8/scanner.rl:506
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.setTokenPosition(tkn)
			tok = token.T_STRING
			{
				(lex.p)++
				lex.cs = 578
				goto _out
			}
		}
		goto st578
	st578:
		// line NONE:1
		lex.ts = 0

		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof578
		}
	st_case_578:
		// line NONE:1
		lex.ts = (lex.p)

		// line internal/php8/scanner.go:24301
		switch lex.data[(lex.p)] {
		case 10:
			goto tr886
		case 13:
			goto tr887
		case 32:
			goto tr885
		case 33:
			goto tr888
		case 35:
			goto tr885
		case 36:
			goto st581
		case 37:
			goto tr888
		case 39:
			goto tr885
		case 48:
			goto tr890
		case 92:
			goto tr885
		case 93:
			goto tr892
		case 96:
			goto tr884
		case 124:
			goto tr888
		case 126:
			goto tr888
		}
		switch {
		case lex.data[(lex.p)] < 40:
			switch {
			case lex.data[(lex.p)] < 9:
				if lex.data[(lex.p)] <= 8 {
					goto tr884
				}
			case lex.data[(lex.p)] > 12:
				if 14 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 38 {
					goto tr884
				}
			default:
				goto tr885
			}
		case lex.data[(lex.p)] > 47:
			switch {
			case lex.data[(lex.p)] < 58:
				if 49 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 57 {
					goto tr229
				}
			case lex.data[(lex.p)] > 64:
				switch {
				case lex.data[(lex.p)] > 94:
					if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
						goto tr884
					}
				case lex.data[(lex.p)] >= 91:
					goto tr888
				}
			default:
				goto tr888
			}
		default:
			goto tr888
		}
		goto st588
	tr886:
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st579
	st579:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof579
		}
	st_case_579:
		// line internal/php8/scanner.go:24385
		goto tr893
	tr887:
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st580
	st580:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof580
		}
	st_case_580:
		// line internal/php8/scanner.go:24404
		if lex.data[(lex.p)] == 10 {
			goto tr886
		}
		goto tr894
	st581:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof581
		}
	st_case_581:
		if lex.data[(lex.p)] == 96 {
			goto tr895
		}
		switch {
		case lex.data[(lex.p)] < 91:
			if lex.data[(lex.p)] <= 64 {
				goto tr895
			}
		case lex.data[(lex.p)] > 94:
			if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
				goto tr895
			}
		default:
			goto tr895
		}
		goto st582
	st582:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof582
		}
	st_case_582:
		if lex.data[(lex.p)] == 96 {
			goto tr897
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr897
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr897
				}
			case lex.data[(lex.p)] >= 91:
				goto tr897
			}
		default:
			goto tr897
		}
		goto st582
	tr890:
		// line NONE:1
		lex.te = (lex.p) + 1

		goto st583
	st583:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof583
		}
	st_case_583:
		// line internal/php8/scanner.go:24466
		switch lex.data[(lex.p)] {
		case 66:
			goto st150
		case 79:
			goto st151
		case 88:
			goto st152
		case 95:
			goto st149
		case 98:
			goto st150
		case 111:
			goto st151
		case 120:
			goto st152
		}
		if 48 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 57 {
			goto tr229
		}
		goto tr898
	tr229:
		// line NONE:1
		lex.te = (lex.p) + 1

		goto st584
	st584:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof584
		}
	st_case_584:
		// line internal/php8/scanner.go:24497
		if lex.data[(lex.p)] == 95 {
			goto st149
		}
		if 48 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 57 {
			goto tr229
		}
		goto tr898
	st149:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof149
		}
	st_case_149:
		if 48 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 57 {
			goto tr229
		}
		goto tr228
	st150:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof150
		}
	st_case_150:
		if 48 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 49 {
			goto tr230
		}
		goto tr228
	tr230:
		// line NONE:1
		lex.te = (lex.p) + 1

		goto st585
	st585:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof585
		}
	st_case_585:
		// line internal/php8/scanner.go:24533
		if lex.data[(lex.p)] == 95 {
			goto st150
		}
		if 48 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 49 {
			goto tr230
		}
		goto tr898
	st151:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof151
		}
	st_case_151:
		if 48 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 55 {
			goto tr231
		}
		goto tr228
	tr231:
		// line NONE:1
		lex.te = (lex.p) + 1

		goto st586
	st586:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof586
		}
	st_case_586:
		// line internal/php8/scanner.go:24560
		if lex.data[(lex.p)] == 95 {
			goto st151
		}
		if 48 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 55 {
			goto tr231
		}
		goto tr898
	st152:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof152
		}
	st_case_152:
		switch {
		case lex.data[(lex.p)] < 65:
			if 48 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 57 {
				goto tr232
			}
		case lex.data[(lex.p)] > 70:
			if 97 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 102 {
				goto tr232
			}
		default:
			goto tr232
		}
		goto tr228
	tr232:
		// line NONE:1
		lex.te = (lex.p) + 1

		goto st587
	st587:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof587
		}
	st_case_587:
		// line internal/php8/scanner.go:24596
		if lex.data[(lex.p)] == 95 {
			goto st152
		}
		switch {
		case lex.data[(lex.p)] < 65:
			if 48 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 57 {
				goto tr232
			}
		case lex.data[(lex.p)] > 70:
			if 97 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 102 {
				goto tr232
			}
		default:
			goto tr232
		}
		goto tr898
	st588:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof588
		}
	st_case_588:
		if lex.data[(lex.p)] == 96 {
			goto tr903
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr903
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr903
				}
			case lex.data[(lex.p)] >= 91:
				goto tr903
			}
		default:
			goto tr903
		}
		goto st588
	tr233:
		lex.cs = 589
		// line internal/php8/scanner.rl:518
		(lex.p) = (lex.te) - 1
		{
			lex.ungetCnt(1)
			lex.cs = 167
		}
		goto _again
	tr235:
		lex.cs = 589
		// line internal/php8/scanner.rl:517
		lex.te = (lex.p) + 1
		{
			lex.ungetCnt(1)
			lex.setTokenPosition(tkn)
			tok = token.T_STRING_VARNAME
			lex.cs = 167
			{
				(lex.p)++
				goto _out
			}
		}
		goto _again
	tr904:
		lex.cs = 589
		// line internal/php8/scanner.rl:518
		lex.te = (lex.p) + 1
		{
			lex.ungetCnt(1)
			lex.cs = 167
		}
		goto _again
	tr906:
		lex.cs = 589
		// line internal/php8/scanner.rl:518
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.ungetCnt(1)
			lex.cs = 167
		}
		goto _again
	st589:
		// line NONE:1
		lex.ts = 0

		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof589
		}
	st_case_589:
		// line NONE:1
		lex.ts = (lex.p)

		// line internal/php8/scanner.go:24675
		if lex.data[(lex.p)] == 96 {
			goto tr904
		}
		switch {
		case lex.data[(lex.p)] < 91:
			if lex.data[(lex.p)] <= 64 {
				goto tr904
			}
		case lex.data[(lex.p)] > 94:
			if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
				goto tr904
			}
		default:
			goto tr904
		}
		goto tr905
	tr905:
		// line NONE:1
		lex.te = (lex.p) + 1

		goto st590
	st590:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof590
		}
	st_case_590:
		// line internal/php8/scanner.go:24702
		switch lex.data[(lex.p)] {
		case 91:
			goto tr235
		case 96:
			goto tr906
		case 125:
			goto tr235
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr906
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr906
				}
			case lex.data[(lex.p)] >= 92:
				goto tr906
			}
		default:
			goto tr906
		}
		goto st153
	st153:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof153
		}
	st_case_153:
		switch lex.data[(lex.p)] {
		case 91:
			goto tr235
		case 96:
			goto tr233
		case 125:
			goto tr235
		}
		switch {
		case lex.data[(lex.p)] < 58:
			if lex.data[(lex.p)] <= 47 {
				goto tr233
			}
		case lex.data[(lex.p)] > 64:
			switch {
			case lex.data[(lex.p)] > 94:
				if 123 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 127 {
					goto tr233
				}
			case lex.data[(lex.p)] >= 92:
				goto tr233
			}
		default:
			goto tr233
		}
		goto st153
	tr236:
		// line internal/php8/scanner.rl:522
		(lex.p) = (lex.te) - 1
		{
			lex.addFreeFloatingToken(tkn, token.T_WHITESPACE, lex.ts, lex.te)
		}
		goto st591
	tr907:
		lex.cs = 591
		// line internal/php8/scanner.rl:524
		lex.te = (lex.p) + 1
		{
			lex.ungetCnt(1)
			lex.cs = 167
		}
		goto _again
	tr910:
		lex.cs = 591
		// line internal/php8/scanner.rl:523
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.ID(int('('))
			lex.cs = 595
			{
				(lex.p)++
				goto _out
			}
		}
		goto _again
	tr911:
		// line internal/php8/scanner.rl:522
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.addFreeFloatingToken(tkn, token.T_WHITESPACE, lex.ts, lex.te)
		}
		goto st591
	tr913:
		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:522
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.addFreeFloatingToken(tkn, token.T_WHITESPACE, lex.ts, lex.te)
		}
		goto st591
	tr917:
		lex.cs = 591
		// line internal/php8/scanner.rl:524
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.ungetCnt(1)
			lex.cs = 167
		}
		goto _again
	st591:
		// line NONE:1
		lex.ts = 0

		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof591
		}
	st_case_591:
		// line NONE:1
		lex.ts = (lex.p)

		// line internal/php8/scanner.go:24809
		switch lex.data[(lex.p)] {
		case 10:
			goto tr237
		case 13:
			goto tr909
		case 32:
			goto tr908
		case 40:
			goto tr910
		}
		if 9 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 12 {
			goto tr908
		}
		goto tr907
	tr914:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:54

		goto st592
	tr908:
		// line NONE:1
		lex.te = (lex.p) + 1

		goto st592
	st592:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof592
		}
	st_case_592:
		// line internal/php8/scanner.go:24841
		switch lex.data[(lex.p)] {
		case 10:
			goto tr237
		case 13:
			goto tr912
		case 32:
			goto tr908
		}
		if 9 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 12 {
			goto tr908
		}
		goto tr911
	tr237:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st593
	tr915:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st593
	st593:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof593
		}
	st_case_593:
		// line internal/php8/scanner.go:24891
		switch lex.data[(lex.p)] {
		case 10:
			goto tr915
		case 13:
			goto tr916
		case 32:
			goto tr914
		}
		if 9 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 12 {
			goto tr914
		}
		goto tr913
	tr912:
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st154
	tr916:
		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st154
	st154:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof154
		}
	st_case_154:
		// line internal/php8/scanner.go:24935
		if lex.data[(lex.p)] == 10 {
			goto tr237
		}
		goto tr236
	tr909:
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st594
	st594:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof594
		}
	st_case_594:
		// line internal/php8/scanner.go:24957
		if lex.data[(lex.p)] == 10 {
			goto tr237
		}
		goto tr917
	tr238:
		// line internal/php8/scanner.rl:528
		(lex.p) = (lex.te) - 1
		{
			lex.addFreeFloatingToken(tkn, token.T_WHITESPACE, lex.ts, lex.te)
		}
		goto st595
	tr918:
		lex.cs = 595
		// line internal/php8/scanner.rl:530
		lex.te = (lex.p) + 1
		{
			lex.ungetCnt(1)
			lex.cs = 167
		}
		goto _again
	tr921:
		lex.cs = 595
		// line internal/php8/scanner.rl:529
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.ID(int(')'))
			lex.cs = 599
			{
				(lex.p)++
				goto _out
			}
		}
		goto _again
	tr922:
		// line internal/php8/scanner.rl:528
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.addFreeFloatingToken(tkn, token.T_WHITESPACE, lex.ts, lex.te)
		}
		goto st595
	tr924:
		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:528
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.addFreeFloatingToken(tkn, token.T_WHITESPACE, lex.ts, lex.te)
		}
		goto st595
	tr928:
		lex.cs = 595
		// line internal/php8/scanner.rl:530
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.ungetCnt(1)
			lex.cs = 167
		}
		goto _again
	st595:
		// line NONE:1
		lex.ts = 0

		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof595
		}
	st_case_595:
		// line NONE:1
		lex.ts = (lex.p)

		// line internal/php8/scanner.go:25011
		switch lex.data[(lex.p)] {
		case 10:
			goto tr239
		case 13:
			goto tr920
		case 32:
			goto tr919
		case 41:
			goto tr921
		}
		if 9 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 12 {
			goto tr919
		}
		goto tr918
	tr925:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:54

		goto st596
	tr919:
		// line NONE:1
		lex.te = (lex.p) + 1

		goto st596
	st596:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof596
		}
	st_case_596:
		// line internal/php8/scanner.go:25043
		switch lex.data[(lex.p)] {
		case 10:
			goto tr239
		case 13:
			goto tr923
		case 32:
			goto tr919
		}
		if 9 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 12 {
			goto tr919
		}
		goto tr922
	tr239:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st597
	tr926:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st597
	st597:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof597
		}
	st_case_597:
		// line internal/php8/scanner.go:25093
		switch lex.data[(lex.p)] {
		case 10:
			goto tr926
		case 13:
			goto tr927
		case 32:
			goto tr925
		}
		if 9 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 12 {
			goto tr925
		}
		goto tr924
	tr923:
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st155
	tr927:
		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st155
	st155:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof155
		}
	st_case_155:
		// line internal/php8/scanner.go:25137
		if lex.data[(lex.p)] == 10 {
			goto tr239
		}
		goto tr238
	tr920:
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st598
	st598:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof598
		}
	st_case_598:
		// line internal/php8/scanner.go:25159
		if lex.data[(lex.p)] == 10 {
			goto tr239
		}
		goto tr928
	tr240:
		// line internal/php8/scanner.rl:534
		(lex.p) = (lex.te) - 1
		{
			lex.addFreeFloatingToken(tkn, token.T_WHITESPACE, lex.ts, lex.te)
		}
		goto st599
	tr929:
		lex.cs = 599
		// line internal/php8/scanner.rl:536
		lex.te = (lex.p) + 1
		{
			lex.ungetCnt(1)
			lex.cs = 167
		}
		goto _again
	tr932:
		lex.cs = 599
		// line internal/php8/scanner.rl:535
		lex.te = (lex.p) + 1
		{
			lex.setTokenPosition(tkn)
			tok = token.ID(int(';'))
			lex.cs = 603
			{
				(lex.p)++
				goto _out
			}
		}
		goto _again
	tr933:
		// line internal/php8/scanner.rl:534
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.addFreeFloatingToken(tkn, token.T_WHITESPACE, lex.ts, lex.te)
		}
		goto st599
	tr935:
		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:534
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.addFreeFloatingToken(tkn, token.T_WHITESPACE, lex.ts, lex.te)
		}
		goto st599
	tr939:
		lex.cs = 599
		// line internal/php8/scanner.rl:536
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.ungetCnt(1)
			lex.cs = 167
		}
		goto _again
	st599:
		// line NONE:1
		lex.ts = 0

		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof599
		}
	st_case_599:
		// line NONE:1
		lex.ts = (lex.p)

		// line internal/php8/scanner.go:25213
		switch lex.data[(lex.p)] {
		case 10:
			goto tr241
		case 13:
			goto tr931
		case 32:
			goto tr930
		case 59:
			goto tr932
		}
		if 9 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 12 {
			goto tr930
		}
		goto tr929
	tr936:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:54

		goto st600
	tr930:
		// line NONE:1
		lex.te = (lex.p) + 1

		goto st600
	st600:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof600
		}
	st_case_600:
		// line internal/php8/scanner.go:25245
		switch lex.data[(lex.p)] {
		case 10:
			goto tr241
		case 13:
			goto tr934
		case 32:
			goto tr930
		}
		if 9 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 12 {
			goto tr930
		}
		goto tr933
	tr241:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st601
	tr937:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st601
	st601:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof601
		}
	st_case_601:
		// line internal/php8/scanner.go:25295
		switch lex.data[(lex.p)] {
		case 10:
			goto tr937
		case 13:
			goto tr938
		case 32:
			goto tr936
		}
		if 9 <= lex.data[(lex.p)] && lex.data[(lex.p)] <= 12 {
			goto tr936
		}
		goto tr935
	tr934:
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st156
	tr938:
		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st156
	st156:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof156
		}
	st_case_156:
		// line internal/php8/scanner.go:25339
		if lex.data[(lex.p)] == 10 {
			goto tr241
		}
		goto tr240
	tr931:
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st602
	st602:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof602
		}
	st_case_602:
		// line internal/php8/scanner.go:25361
		if lex.data[(lex.p)] == 10 {
			goto tr241
		}
		goto tr939
	tr943:
		// line NONE:1
		switch lex.act {
		case 0:
			{
				{
					goto st0
				}
			}
		case 208:
			{
				(lex.p) = (lex.te) - 1
				lex.addFreeFloatingToken(tkn, token.T_HALT_COMPILER, lex.ts, lex.te)
			}
		}

		goto st603
	tr944:
		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:540
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.addFreeFloatingToken(tkn, token.T_HALT_COMPILER, lex.ts, lex.te)
		}
		goto st603
	tr948:
		// line internal/php8/scanner.rl:540
		lex.te = (lex.p)
		(lex.p)--
		{
			lex.addFreeFloatingToken(tkn, token.T_HALT_COMPILER, lex.ts, lex.te)
		}
		goto st603
	st603:
		// line NONE:1
		lex.ts = 0

		// line NONE:1
		lex.act = 0

		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof603
		}
	st_case_603:
		// line NONE:1
		lex.ts = (lex.p)

		// line internal/php8/scanner.go:25405
		switch lex.data[(lex.p)] {
		case 10:
			goto tr941
		case 13:
			goto tr942
		}
		goto tr940
	tr940:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:540
		lex.act = 208
		goto st604
	tr945:
		// line NONE:1
		lex.te = (lex.p) + 1

		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:540
		lex.act = 208
		goto st604
	st604:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof604
		}
	st_case_604:
		// line internal/php8/scanner.go:25434
		switch lex.data[(lex.p)] {
		case 10:
			goto tr941
		case 13:
			goto tr942
		}
		goto tr940
	tr941:
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st605
	tr946:
		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st605
	st605:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof605
		}
	st_case_605:
		// line internal/php8/scanner.go:25473
		switch lex.data[(lex.p)] {
		case 10:
			goto tr946
		case 13:
			goto tr947
		}
		goto tr945
	tr942:
		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st606
	tr947:
		// line internal/php8/scanner.rl:54

		// line internal/php8/scanner.rl:38

		if lex.data[lex.p] == '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		if lex.data[lex.p] == '\r' && lex.data[lex.p+1] != '\n' {
			lex.newLines.Append(lex.p + 1)
		}

		goto st606
	st606:
		if (lex.p)++; (lex.p) == (lex.pe) {
			goto _test_eof606
		}
	st_case_606:
		// line internal/php8/scanner.go:25512
		switch lex.data[(lex.p)] {
		case 10:
			goto tr941
		case 13:
			goto tr942
		}
		goto tr940
	st_out:
	_test_eof157:
		lex.cs = 157
		goto _test_eof
	_test_eof158:
		lex.cs = 158
		goto _test_eof
	_test_eof1:
		lex.cs = 1
		goto _test_eof
	_test_eof159:
		lex.cs = 159
		goto _test_eof
	_test_eof160:
		lex.cs = 160
		goto _test_eof
	_test_eof161:
		lex.cs = 161
		goto _test_eof
	_test_eof162:
		lex.cs = 162
		goto _test_eof
	_test_eof163:
		lex.cs = 163
		goto _test_eof
	_test_eof164:
		lex.cs = 164
		goto _test_eof
	_test_eof165:
		lex.cs = 165
		goto _test_eof
	_test_eof2:
		lex.cs = 2
		goto _test_eof
	_test_eof3:
		lex.cs = 3
		goto _test_eof
	_test_eof4:
		lex.cs = 4
		goto _test_eof
	_test_eof166:
		lex.cs = 166
		goto _test_eof
	_test_eof5:
		lex.cs = 5
		goto _test_eof
	_test_eof167:
		lex.cs = 167
		goto _test_eof
	_test_eof168:
		lex.cs = 168
		goto _test_eof
	_test_eof169:
		lex.cs = 169
		goto _test_eof
	_test_eof6:
		lex.cs = 6
		goto _test_eof
	_test_eof170:
		lex.cs = 170
		goto _test_eof
	_test_eof171:
		lex.cs = 171
		goto _test_eof
	_test_eof172:
		lex.cs = 172
		goto _test_eof
	_test_eof173:
		lex.cs = 173
		goto _test_eof
	_test_eof7:
		lex.cs = 7
		goto _test_eof
	_test_eof8:
		lex.cs = 8
		goto _test_eof
	_test_eof9:
		lex.cs = 9
		goto _test_eof
	_test_eof10:
		lex.cs = 10
		goto _test_eof
	_test_eof174:
		lex.cs = 174
		goto _test_eof
	_test_eof175:
		lex.cs = 175
		goto _test_eof
	_test_eof176:
		lex.cs = 176
		goto _test_eof
	_test_eof177:
		lex.cs = 177
		goto _test_eof
	_test_eof178:
		lex.cs = 178
		goto _test_eof
	_test_eof179:
		lex.cs = 179
		goto _test_eof
	_test_eof180:
		lex.cs = 180
		goto _test_eof
	_test_eof181:
		lex.cs = 181
		goto _test_eof
	_test_eof182:
		lex.cs = 182
		goto _test_eof
	_test_eof183:
		lex.cs = 183
		goto _test_eof
	_test_eof184:
		lex.cs = 184
		goto _test_eof
	_test_eof185:
		lex.cs = 185
		goto _test_eof
	_test_eof11:
		lex.cs = 11
		goto _test_eof
	_test_eof186:
		lex.cs = 186
		goto _test_eof
	_test_eof12:
		lex.cs = 12
		goto _test_eof
	_test_eof187:
		lex.cs = 187
		goto _test_eof
	_test_eof13:
		lex.cs = 13
		goto _test_eof
	_test_eof14:
		lex.cs = 14
		goto _test_eof
	_test_eof188:
		lex.cs = 188
		goto _test_eof
	_test_eof15:
		lex.cs = 15
		goto _test_eof
	_test_eof16:
		lex.cs = 16
		goto _test_eof
	_test_eof17:
		lex.cs = 17
		goto _test_eof
	_test_eof18:
		lex.cs = 18
		goto _test_eof
	_test_eof19:
		lex.cs = 19
		goto _test_eof
	_test_eof20:
		lex.cs = 20
		goto _test_eof
	_test_eof21:
		lex.cs = 21
		goto _test_eof
	_test_eof22:
		lex.cs = 22
		goto _test_eof
	_test_eof23:
		lex.cs = 23
		goto _test_eof
	_test_eof24:
		lex.cs = 24
		goto _test_eof
	_test_eof25:
		lex.cs = 25
		goto _test_eof
	_test_eof26:
		lex.cs = 26
		goto _test_eof
	_test_eof27:
		lex.cs = 27
		goto _test_eof
	_test_eof28:
		lex.cs = 28
		goto _test_eof
	_test_eof29:
		lex.cs = 29
		goto _test_eof
	_test_eof30:
		lex.cs = 30
		goto _test_eof
	_test_eof31:
		lex.cs = 31
		goto _test_eof
	_test_eof32:
		lex.cs = 32
		goto _test_eof
	_test_eof33:
		lex.cs = 33
		goto _test_eof
	_test_eof34:
		lex.cs = 34
		goto _test_eof
	_test_eof35:
		lex.cs = 35
		goto _test_eof
	_test_eof36:
		lex.cs = 36
		goto _test_eof
	_test_eof37:
		lex.cs = 37
		goto _test_eof
	_test_eof38:
		lex.cs = 38
		goto _test_eof
	_test_eof39:
		lex.cs = 39
		goto _test_eof
	_test_eof40:
		lex.cs = 40
		goto _test_eof
	_test_eof41:
		lex.cs = 41
		goto _test_eof
	_test_eof42:
		lex.cs = 42
		goto _test_eof
	_test_eof43:
		lex.cs = 43
		goto _test_eof
	_test_eof44:
		lex.cs = 44
		goto _test_eof
	_test_eof45:
		lex.cs = 45
		goto _test_eof
	_test_eof46:
		lex.cs = 46
		goto _test_eof
	_test_eof47:
		lex.cs = 47
		goto _test_eof
	_test_eof48:
		lex.cs = 48
		goto _test_eof
	_test_eof49:
		lex.cs = 49
		goto _test_eof
	_test_eof50:
		lex.cs = 50
		goto _test_eof
	_test_eof51:
		lex.cs = 51
		goto _test_eof
	_test_eof52:
		lex.cs = 52
		goto _test_eof
	_test_eof53:
		lex.cs = 53
		goto _test_eof
	_test_eof54:
		lex.cs = 54
		goto _test_eof
	_test_eof55:
		lex.cs = 55
		goto _test_eof
	_test_eof56:
		lex.cs = 56
		goto _test_eof
	_test_eof57:
		lex.cs = 57
		goto _test_eof
	_test_eof58:
		lex.cs = 58
		goto _test_eof
	_test_eof59:
		lex.cs = 59
		goto _test_eof
	_test_eof60:
		lex.cs = 60
		goto _test_eof
	_test_eof61:
		lex.cs = 61
		goto _test_eof
	_test_eof62:
		lex.cs = 62
		goto _test_eof
	_test_eof63:
		lex.cs = 63
		goto _test_eof
	_test_eof64:
		lex.cs = 64
		goto _test_eof
	_test_eof65:
		lex.cs = 65
		goto _test_eof
	_test_eof66:
		lex.cs = 66
		goto _test_eof
	_test_eof67:
		lex.cs = 67
		goto _test_eof
	_test_eof68:
		lex.cs = 68
		goto _test_eof
	_test_eof69:
		lex.cs = 69
		goto _test_eof
	_test_eof189:
		lex.cs = 189
		goto _test_eof
	_test_eof190:
		lex.cs = 190
		goto _test_eof
	_test_eof191:
		lex.cs = 191
		goto _test_eof
	_test_eof192:
		lex.cs = 192
		goto _test_eof
	_test_eof193:
		lex.cs = 193
		goto _test_eof
	_test_eof70:
		lex.cs = 70
		goto _test_eof
	_test_eof194:
		lex.cs = 194
		goto _test_eof
	_test_eof71:
		lex.cs = 71
		goto _test_eof
	_test_eof72:
		lex.cs = 72
		goto _test_eof
	_test_eof195:
		lex.cs = 195
		goto _test_eof
	_test_eof73:
		lex.cs = 73
		goto _test_eof
	_test_eof196:
		lex.cs = 196
		goto _test_eof
	_test_eof74:
		lex.cs = 74
		goto _test_eof
	_test_eof75:
		lex.cs = 75
		goto _test_eof
	_test_eof76:
		lex.cs = 76
		goto _test_eof
	_test_eof197:
		lex.cs = 197
		goto _test_eof
	_test_eof198:
		lex.cs = 198
		goto _test_eof
	_test_eof199:
		lex.cs = 199
		goto _test_eof
	_test_eof77:
		lex.cs = 77
		goto _test_eof
	_test_eof78:
		lex.cs = 78
		goto _test_eof
	_test_eof200:
		lex.cs = 200
		goto _test_eof
	_test_eof79:
		lex.cs = 79
		goto _test_eof
	_test_eof201:
		lex.cs = 201
		goto _test_eof
	_test_eof80:
		lex.cs = 80
		goto _test_eof
	_test_eof202:
		lex.cs = 202
		goto _test_eof
	_test_eof203:
		lex.cs = 203
		goto _test_eof
	_test_eof204:
		lex.cs = 204
		goto _test_eof
	_test_eof81:
		lex.cs = 81
		goto _test_eof
	_test_eof82:
		lex.cs = 82
		goto _test_eof
	_test_eof83:
		lex.cs = 83
		goto _test_eof
	_test_eof84:
		lex.cs = 84
		goto _test_eof
	_test_eof205:
		lex.cs = 205
		goto _test_eof
	_test_eof206:
		lex.cs = 206
		goto _test_eof
	_test_eof85:
		lex.cs = 85
		goto _test_eof
	_test_eof207:
		lex.cs = 207
		goto _test_eof
	_test_eof208:
		lex.cs = 208
		goto _test_eof
	_test_eof86:
		lex.cs = 86
		goto _test_eof
	_test_eof87:
		lex.cs = 87
		goto _test_eof
	_test_eof88:
		lex.cs = 88
		goto _test_eof
	_test_eof89:
		lex.cs = 89
		goto _test_eof
	_test_eof209:
		lex.cs = 209
		goto _test_eof
	_test_eof90:
		lex.cs = 90
		goto _test_eof
	_test_eof91:
		lex.cs = 91
		goto _test_eof
	_test_eof92:
		lex.cs = 92
		goto _test_eof
	_test_eof93:
		lex.cs = 93
		goto _test_eof
	_test_eof210:
		lex.cs = 210
		goto _test_eof
	_test_eof211:
		lex.cs = 211
		goto _test_eof
	_test_eof212:
		lex.cs = 212
		goto _test_eof
	_test_eof213:
		lex.cs = 213
		goto _test_eof
	_test_eof214:
		lex.cs = 214
		goto _test_eof
	_test_eof215:
		lex.cs = 215
		goto _test_eof
	_test_eof94:
		lex.cs = 94
		goto _test_eof
	_test_eof216:
		lex.cs = 216
		goto _test_eof
	_test_eof217:
		lex.cs = 217
		goto _test_eof
	_test_eof95:
		lex.cs = 95
		goto _test_eof
	_test_eof218:
		lex.cs = 218
		goto _test_eof
	_test_eof219:
		lex.cs = 219
		goto _test_eof
	_test_eof220:
		lex.cs = 220
		goto _test_eof
	_test_eof96:
		lex.cs = 96
		goto _test_eof
	_test_eof221:
		lex.cs = 221
		goto _test_eof
	_test_eof222:
		lex.cs = 222
		goto _test_eof
	_test_eof223:
		lex.cs = 223
		goto _test_eof
	_test_eof224:
		lex.cs = 224
		goto _test_eof
	_test_eof225:
		lex.cs = 225
		goto _test_eof
	_test_eof226:
		lex.cs = 226
		goto _test_eof
	_test_eof227:
		lex.cs = 227
		goto _test_eof
	_test_eof228:
		lex.cs = 228
		goto _test_eof
	_test_eof229:
		lex.cs = 229
		goto _test_eof
	_test_eof230:
		lex.cs = 230
		goto _test_eof
	_test_eof231:
		lex.cs = 231
		goto _test_eof
	_test_eof232:
		lex.cs = 232
		goto _test_eof
	_test_eof97:
		lex.cs = 97
		goto _test_eof
	_test_eof98:
		lex.cs = 98
		goto _test_eof
	_test_eof233:
		lex.cs = 233
		goto _test_eof
	_test_eof234:
		lex.cs = 234
		goto _test_eof
	_test_eof235:
		lex.cs = 235
		goto _test_eof
	_test_eof236:
		lex.cs = 236
		goto _test_eof
	_test_eof237:
		lex.cs = 237
		goto _test_eof
	_test_eof238:
		lex.cs = 238
		goto _test_eof
	_test_eof239:
		lex.cs = 239
		goto _test_eof
	_test_eof240:
		lex.cs = 240
		goto _test_eof
	_test_eof241:
		lex.cs = 241
		goto _test_eof
	_test_eof242:
		lex.cs = 242
		goto _test_eof
	_test_eof243:
		lex.cs = 243
		goto _test_eof
	_test_eof244:
		lex.cs = 244
		goto _test_eof
	_test_eof245:
		lex.cs = 245
		goto _test_eof
	_test_eof246:
		lex.cs = 246
		goto _test_eof
	_test_eof247:
		lex.cs = 247
		goto _test_eof
	_test_eof248:
		lex.cs = 248
		goto _test_eof
	_test_eof249:
		lex.cs = 249
		goto _test_eof
	_test_eof250:
		lex.cs = 250
		goto _test_eof
	_test_eof251:
		lex.cs = 251
		goto _test_eof
	_test_eof252:
		lex.cs = 252
		goto _test_eof
	_test_eof253:
		lex.cs = 253
		goto _test_eof
	_test_eof254:
		lex.cs = 254
		goto _test_eof
	_test_eof255:
		lex.cs = 255
		goto _test_eof
	_test_eof256:
		lex.cs = 256
		goto _test_eof
	_test_eof257:
		lex.cs = 257
		goto _test_eof
	_test_eof258:
		lex.cs = 258
		goto _test_eof
	_test_eof259:
		lex.cs = 259
		goto _test_eof
	_test_eof260:
		lex.cs = 260
		goto _test_eof
	_test_eof261:
		lex.cs = 261
		goto _test_eof
	_test_eof262:
		lex.cs = 262
		goto _test_eof
	_test_eof263:
		lex.cs = 263
		goto _test_eof
	_test_eof264:
		lex.cs = 264
		goto _test_eof
	_test_eof265:
		lex.cs = 265
		goto _test_eof
	_test_eof266:
		lex.cs = 266
		goto _test_eof
	_test_eof267:
		lex.cs = 267
		goto _test_eof
	_test_eof268:
		lex.cs = 268
		goto _test_eof
	_test_eof269:
		lex.cs = 269
		goto _test_eof
	_test_eof270:
		lex.cs = 270
		goto _test_eof
	_test_eof271:
		lex.cs = 271
		goto _test_eof
	_test_eof272:
		lex.cs = 272
		goto _test_eof
	_test_eof273:
		lex.cs = 273
		goto _test_eof
	_test_eof274:
		lex.cs = 274
		goto _test_eof
	_test_eof275:
		lex.cs = 275
		goto _test_eof
	_test_eof276:
		lex.cs = 276
		goto _test_eof
	_test_eof277:
		lex.cs = 277
		goto _test_eof
	_test_eof278:
		lex.cs = 278
		goto _test_eof
	_test_eof279:
		lex.cs = 279
		goto _test_eof
	_test_eof280:
		lex.cs = 280
		goto _test_eof
	_test_eof281:
		lex.cs = 281
		goto _test_eof
	_test_eof282:
		lex.cs = 282
		goto _test_eof
	_test_eof283:
		lex.cs = 283
		goto _test_eof
	_test_eof284:
		lex.cs = 284
		goto _test_eof
	_test_eof285:
		lex.cs = 285
		goto _test_eof
	_test_eof286:
		lex.cs = 286
		goto _test_eof
	_test_eof287:
		lex.cs = 287
		goto _test_eof
	_test_eof288:
		lex.cs = 288
		goto _test_eof
	_test_eof289:
		lex.cs = 289
		goto _test_eof
	_test_eof290:
		lex.cs = 290
		goto _test_eof
	_test_eof291:
		lex.cs = 291
		goto _test_eof
	_test_eof292:
		lex.cs = 292
		goto _test_eof
	_test_eof293:
		lex.cs = 293
		goto _test_eof
	_test_eof294:
		lex.cs = 294
		goto _test_eof
	_test_eof295:
		lex.cs = 295
		goto _test_eof
	_test_eof296:
		lex.cs = 296
		goto _test_eof
	_test_eof297:
		lex.cs = 297
		goto _test_eof
	_test_eof298:
		lex.cs = 298
		goto _test_eof
	_test_eof299:
		lex.cs = 299
		goto _test_eof
	_test_eof300:
		lex.cs = 300
		goto _test_eof
	_test_eof301:
		lex.cs = 301
		goto _test_eof
	_test_eof302:
		lex.cs = 302
		goto _test_eof
	_test_eof303:
		lex.cs = 303
		goto _test_eof
	_test_eof304:
		lex.cs = 304
		goto _test_eof
	_test_eof305:
		lex.cs = 305
		goto _test_eof
	_test_eof306:
		lex.cs = 306
		goto _test_eof
	_test_eof307:
		lex.cs = 307
		goto _test_eof
	_test_eof308:
		lex.cs = 308
		goto _test_eof
	_test_eof309:
		lex.cs = 309
		goto _test_eof
	_test_eof310:
		lex.cs = 310
		goto _test_eof
	_test_eof311:
		lex.cs = 311
		goto _test_eof
	_test_eof99:
		lex.cs = 99
		goto _test_eof
	_test_eof100:
		lex.cs = 100
		goto _test_eof
	_test_eof101:
		lex.cs = 101
		goto _test_eof
	_test_eof102:
		lex.cs = 102
		goto _test_eof
	_test_eof103:
		lex.cs = 103
		goto _test_eof
	_test_eof104:
		lex.cs = 104
		goto _test_eof
	_test_eof105:
		lex.cs = 105
		goto _test_eof
	_test_eof106:
		lex.cs = 106
		goto _test_eof
	_test_eof312:
		lex.cs = 312
		goto _test_eof
	_test_eof107:
		lex.cs = 107
		goto _test_eof
	_test_eof108:
		lex.cs = 108
		goto _test_eof
	_test_eof109:
		lex.cs = 109
		goto _test_eof
	_test_eof110:
		lex.cs = 110
		goto _test_eof
	_test_eof111:
		lex.cs = 111
		goto _test_eof
	_test_eof313:
		lex.cs = 313
		goto _test_eof
	_test_eof112:
		lex.cs = 112
		goto _test_eof
	_test_eof113:
		lex.cs = 113
		goto _test_eof
	_test_eof114:
		lex.cs = 114
		goto _test_eof
	_test_eof115:
		lex.cs = 115
		goto _test_eof
	_test_eof116:
		lex.cs = 116
		goto _test_eof
	_test_eof117:
		lex.cs = 117
		goto _test_eof
	_test_eof118:
		lex.cs = 118
		goto _test_eof
	_test_eof314:
		lex.cs = 314
		goto _test_eof
	_test_eof315:
		lex.cs = 315
		goto _test_eof
	_test_eof316:
		lex.cs = 316
		goto _test_eof
	_test_eof317:
		lex.cs = 317
		goto _test_eof
	_test_eof318:
		lex.cs = 318
		goto _test_eof
	_test_eof319:
		lex.cs = 319
		goto _test_eof
	_test_eof320:
		lex.cs = 320
		goto _test_eof
	_test_eof321:
		lex.cs = 321
		goto _test_eof
	_test_eof322:
		lex.cs = 322
		goto _test_eof
	_test_eof323:
		lex.cs = 323
		goto _test_eof
	_test_eof324:
		lex.cs = 324
		goto _test_eof
	_test_eof325:
		lex.cs = 325
		goto _test_eof
	_test_eof326:
		lex.cs = 326
		goto _test_eof
	_test_eof327:
		lex.cs = 327
		goto _test_eof
	_test_eof328:
		lex.cs = 328
		goto _test_eof
	_test_eof329:
		lex.cs = 329
		goto _test_eof
	_test_eof330:
		lex.cs = 330
		goto _test_eof
	_test_eof331:
		lex.cs = 331
		goto _test_eof
	_test_eof332:
		lex.cs = 332
		goto _test_eof
	_test_eof333:
		lex.cs = 333
		goto _test_eof
	_test_eof334:
		lex.cs = 334
		goto _test_eof
	_test_eof335:
		lex.cs = 335
		goto _test_eof
	_test_eof336:
		lex.cs = 336
		goto _test_eof
	_test_eof337:
		lex.cs = 337
		goto _test_eof
	_test_eof338:
		lex.cs = 338
		goto _test_eof
	_test_eof339:
		lex.cs = 339
		goto _test_eof
	_test_eof340:
		lex.cs = 340
		goto _test_eof
	_test_eof341:
		lex.cs = 341
		goto _test_eof
	_test_eof342:
		lex.cs = 342
		goto _test_eof
	_test_eof343:
		lex.cs = 343
		goto _test_eof
	_test_eof344:
		lex.cs = 344
		goto _test_eof
	_test_eof345:
		lex.cs = 345
		goto _test_eof
	_test_eof346:
		lex.cs = 346
		goto _test_eof
	_test_eof347:
		lex.cs = 347
		goto _test_eof
	_test_eof348:
		lex.cs = 348
		goto _test_eof
	_test_eof349:
		lex.cs = 349
		goto _test_eof
	_test_eof350:
		lex.cs = 350
		goto _test_eof
	_test_eof351:
		lex.cs = 351
		goto _test_eof
	_test_eof352:
		lex.cs = 352
		goto _test_eof
	_test_eof353:
		lex.cs = 353
		goto _test_eof
	_test_eof354:
		lex.cs = 354
		goto _test_eof
	_test_eof355:
		lex.cs = 355
		goto _test_eof
	_test_eof356:
		lex.cs = 356
		goto _test_eof
	_test_eof357:
		lex.cs = 357
		goto _test_eof
	_test_eof358:
		lex.cs = 358
		goto _test_eof
	_test_eof359:
		lex.cs = 359
		goto _test_eof
	_test_eof360:
		lex.cs = 360
		goto _test_eof
	_test_eof361:
		lex.cs = 361
		goto _test_eof
	_test_eof362:
		lex.cs = 362
		goto _test_eof
	_test_eof363:
		lex.cs = 363
		goto _test_eof
	_test_eof364:
		lex.cs = 364
		goto _test_eof
	_test_eof365:
		lex.cs = 365
		goto _test_eof
	_test_eof366:
		lex.cs = 366
		goto _test_eof
	_test_eof367:
		lex.cs = 367
		goto _test_eof
	_test_eof368:
		lex.cs = 368
		goto _test_eof
	_test_eof369:
		lex.cs = 369
		goto _test_eof
	_test_eof370:
		lex.cs = 370
		goto _test_eof
	_test_eof371:
		lex.cs = 371
		goto _test_eof
	_test_eof372:
		lex.cs = 372
		goto _test_eof
	_test_eof373:
		lex.cs = 373
		goto _test_eof
	_test_eof374:
		lex.cs = 374
		goto _test_eof
	_test_eof375:
		lex.cs = 375
		goto _test_eof
	_test_eof376:
		lex.cs = 376
		goto _test_eof
	_test_eof377:
		lex.cs = 377
		goto _test_eof
	_test_eof378:
		lex.cs = 378
		goto _test_eof
	_test_eof379:
		lex.cs = 379
		goto _test_eof
	_test_eof380:
		lex.cs = 380
		goto _test_eof
	_test_eof381:
		lex.cs = 381
		goto _test_eof
	_test_eof382:
		lex.cs = 382
		goto _test_eof
	_test_eof383:
		lex.cs = 383
		goto _test_eof
	_test_eof384:
		lex.cs = 384
		goto _test_eof
	_test_eof385:
		lex.cs = 385
		goto _test_eof
	_test_eof386:
		lex.cs = 386
		goto _test_eof
	_test_eof387:
		lex.cs = 387
		goto _test_eof
	_test_eof388:
		lex.cs = 388
		goto _test_eof
	_test_eof389:
		lex.cs = 389
		goto _test_eof
	_test_eof390:
		lex.cs = 390
		goto _test_eof
	_test_eof391:
		lex.cs = 391
		goto _test_eof
	_test_eof392:
		lex.cs = 392
		goto _test_eof
	_test_eof393:
		lex.cs = 393
		goto _test_eof
	_test_eof394:
		lex.cs = 394
		goto _test_eof
	_test_eof119:
		lex.cs = 119
		goto _test_eof
	_test_eof395:
		lex.cs = 395
		goto _test_eof
	_test_eof396:
		lex.cs = 396
		goto _test_eof
	_test_eof397:
		lex.cs = 397
		goto _test_eof
	_test_eof398:
		lex.cs = 398
		goto _test_eof
	_test_eof399:
		lex.cs = 399
		goto _test_eof
	_test_eof400:
		lex.cs = 400
		goto _test_eof
	_test_eof401:
		lex.cs = 401
		goto _test_eof
	_test_eof402:
		lex.cs = 402
		goto _test_eof
	_test_eof403:
		lex.cs = 403
		goto _test_eof
	_test_eof404:
		lex.cs = 404
		goto _test_eof
	_test_eof405:
		lex.cs = 405
		goto _test_eof
	_test_eof120:
		lex.cs = 120
		goto _test_eof
	_test_eof121:
		lex.cs = 121
		goto _test_eof
	_test_eof122:
		lex.cs = 122
		goto _test_eof
	_test_eof123:
		lex.cs = 123
		goto _test_eof
	_test_eof406:
		lex.cs = 406
		goto _test_eof
	_test_eof407:
		lex.cs = 407
		goto _test_eof
	_test_eof408:
		lex.cs = 408
		goto _test_eof
	_test_eof409:
		lex.cs = 409
		goto _test_eof
	_test_eof410:
		lex.cs = 410
		goto _test_eof
	_test_eof411:
		lex.cs = 411
		goto _test_eof
	_test_eof412:
		lex.cs = 412
		goto _test_eof
	_test_eof124:
		lex.cs = 124
		goto _test_eof
	_test_eof125:
		lex.cs = 125
		goto _test_eof
	_test_eof126:
		lex.cs = 126
		goto _test_eof
	_test_eof127:
		lex.cs = 127
		goto _test_eof
	_test_eof413:
		lex.cs = 413
		goto _test_eof
	_test_eof414:
		lex.cs = 414
		goto _test_eof
	_test_eof415:
		lex.cs = 415
		goto _test_eof
	_test_eof416:
		lex.cs = 416
		goto _test_eof
	_test_eof417:
		lex.cs = 417
		goto _test_eof
	_test_eof128:
		lex.cs = 128
		goto _test_eof
	_test_eof129:
		lex.cs = 129
		goto _test_eof
	_test_eof130:
		lex.cs = 130
		goto _test_eof
	_test_eof131:
		lex.cs = 131
		goto _test_eof
	_test_eof418:
		lex.cs = 418
		goto _test_eof
	_test_eof419:
		lex.cs = 419
		goto _test_eof
	_test_eof420:
		lex.cs = 420
		goto _test_eof
	_test_eof421:
		lex.cs = 421
		goto _test_eof
	_test_eof422:
		lex.cs = 422
		goto _test_eof
	_test_eof423:
		lex.cs = 423
		goto _test_eof
	_test_eof424:
		lex.cs = 424
		goto _test_eof
	_test_eof425:
		lex.cs = 425
		goto _test_eof
	_test_eof426:
		lex.cs = 426
		goto _test_eof
	_test_eof427:
		lex.cs = 427
		goto _test_eof
	_test_eof428:
		lex.cs = 428
		goto _test_eof
	_test_eof429:
		lex.cs = 429
		goto _test_eof
	_test_eof430:
		lex.cs = 430
		goto _test_eof
	_test_eof431:
		lex.cs = 431
		goto _test_eof
	_test_eof432:
		lex.cs = 432
		goto _test_eof
	_test_eof433:
		lex.cs = 433
		goto _test_eof
	_test_eof434:
		lex.cs = 434
		goto _test_eof
	_test_eof435:
		lex.cs = 435
		goto _test_eof
	_test_eof436:
		lex.cs = 436
		goto _test_eof
	_test_eof437:
		lex.cs = 437
		goto _test_eof
	_test_eof438:
		lex.cs = 438
		goto _test_eof
	_test_eof439:
		lex.cs = 439
		goto _test_eof
	_test_eof440:
		lex.cs = 440
		goto _test_eof
	_test_eof441:
		lex.cs = 441
		goto _test_eof
	_test_eof442:
		lex.cs = 442
		goto _test_eof
	_test_eof443:
		lex.cs = 443
		goto _test_eof
	_test_eof444:
		lex.cs = 444
		goto _test_eof
	_test_eof445:
		lex.cs = 445
		goto _test_eof
	_test_eof446:
		lex.cs = 446
		goto _test_eof
	_test_eof447:
		lex.cs = 447
		goto _test_eof
	_test_eof448:
		lex.cs = 448
		goto _test_eof
	_test_eof449:
		lex.cs = 449
		goto _test_eof
	_test_eof450:
		lex.cs = 450
		goto _test_eof
	_test_eof451:
		lex.cs = 451
		goto _test_eof
	_test_eof452:
		lex.cs = 452
		goto _test_eof
	_test_eof453:
		lex.cs = 453
		goto _test_eof
	_test_eof454:
		lex.cs = 454
		goto _test_eof
	_test_eof455:
		lex.cs = 455
		goto _test_eof
	_test_eof456:
		lex.cs = 456
		goto _test_eof
	_test_eof457:
		lex.cs = 457
		goto _test_eof
	_test_eof458:
		lex.cs = 458
		goto _test_eof
	_test_eof459:
		lex.cs = 459
		goto _test_eof
	_test_eof460:
		lex.cs = 460
		goto _test_eof
	_test_eof461:
		lex.cs = 461
		goto _test_eof
	_test_eof462:
		lex.cs = 462
		goto _test_eof
	_test_eof463:
		lex.cs = 463
		goto _test_eof
	_test_eof464:
		lex.cs = 464
		goto _test_eof
	_test_eof465:
		lex.cs = 465
		goto _test_eof
	_test_eof466:
		lex.cs = 466
		goto _test_eof
	_test_eof467:
		lex.cs = 467
		goto _test_eof
	_test_eof468:
		lex.cs = 468
		goto _test_eof
	_test_eof469:
		lex.cs = 469
		goto _test_eof
	_test_eof470:
		lex.cs = 470
		goto _test_eof
	_test_eof132:
		lex.cs = 132
		goto _test_eof
	_test_eof133:
		lex.cs = 133
		goto _test_eof
	_test_eof134:
		lex.cs = 134
		goto _test_eof
	_test_eof135:
		lex.cs = 135
		goto _test_eof
	_test_eof136:
		lex.cs = 136
		goto _test_eof
	_test_eof137:
		lex.cs = 137
		goto _test_eof
	_test_eof471:
		lex.cs = 471
		goto _test_eof
	_test_eof472:
		lex.cs = 472
		goto _test_eof
	_test_eof138:
		lex.cs = 138
		goto _test_eof
	_test_eof473:
		lex.cs = 473
		goto _test_eof
	_test_eof474:
		lex.cs = 474
		goto _test_eof
	_test_eof475:
		lex.cs = 475
		goto _test_eof
	_test_eof476:
		lex.cs = 476
		goto _test_eof
	_test_eof477:
		lex.cs = 477
		goto _test_eof
	_test_eof478:
		lex.cs = 478
		goto _test_eof
	_test_eof479:
		lex.cs = 479
		goto _test_eof
	_test_eof480:
		lex.cs = 480
		goto _test_eof
	_test_eof481:
		lex.cs = 481
		goto _test_eof
	_test_eof482:
		lex.cs = 482
		goto _test_eof
	_test_eof483:
		lex.cs = 483
		goto _test_eof
	_test_eof484:
		lex.cs = 484
		goto _test_eof
	_test_eof485:
		lex.cs = 485
		goto _test_eof
	_test_eof486:
		lex.cs = 486
		goto _test_eof
	_test_eof487:
		lex.cs = 487
		goto _test_eof
	_test_eof488:
		lex.cs = 488
		goto _test_eof
	_test_eof489:
		lex.cs = 489
		goto _test_eof
	_test_eof490:
		lex.cs = 490
		goto _test_eof
	_test_eof491:
		lex.cs = 491
		goto _test_eof
	_test_eof492:
		lex.cs = 492
		goto _test_eof
	_test_eof493:
		lex.cs = 493
		goto _test_eof
	_test_eof494:
		lex.cs = 494
		goto _test_eof
	_test_eof495:
		lex.cs = 495
		goto _test_eof
	_test_eof496:
		lex.cs = 496
		goto _test_eof
	_test_eof497:
		lex.cs = 497
		goto _test_eof
	_test_eof498:
		lex.cs = 498
		goto _test_eof
	_test_eof499:
		lex.cs = 499
		goto _test_eof
	_test_eof500:
		lex.cs = 500
		goto _test_eof
	_test_eof501:
		lex.cs = 501
		goto _test_eof
	_test_eof502:
		lex.cs = 502
		goto _test_eof
	_test_eof503:
		lex.cs = 503
		goto _test_eof
	_test_eof504:
		lex.cs = 504
		goto _test_eof
	_test_eof505:
		lex.cs = 505
		goto _test_eof
	_test_eof506:
		lex.cs = 506
		goto _test_eof
	_test_eof507:
		lex.cs = 507
		goto _test_eof
	_test_eof508:
		lex.cs = 508
		goto _test_eof
	_test_eof509:
		lex.cs = 509
		goto _test_eof
	_test_eof510:
		lex.cs = 510
		goto _test_eof
	_test_eof511:
		lex.cs = 511
		goto _test_eof
	_test_eof512:
		lex.cs = 512
		goto _test_eof
	_test_eof513:
		lex.cs = 513
		goto _test_eof
	_test_eof514:
		lex.cs = 514
		goto _test_eof
	_test_eof515:
		lex.cs = 515
		goto _test_eof
	_test_eof516:
		lex.cs = 516
		goto _test_eof
	_test_eof517:
		lex.cs = 517
		goto _test_eof
	_test_eof518:
		lex.cs = 518
		goto _test_eof
	_test_eof519:
		lex.cs = 519
		goto _test_eof
	_test_eof520:
		lex.cs = 520
		goto _test_eof
	_test_eof521:
		lex.cs = 521
		goto _test_eof
	_test_eof522:
		lex.cs = 522
		goto _test_eof
	_test_eof523:
		lex.cs = 523
		goto _test_eof
	_test_eof524:
		lex.cs = 524
		goto _test_eof
	_test_eof525:
		lex.cs = 525
		goto _test_eof
	_test_eof526:
		lex.cs = 526
		goto _test_eof
	_test_eof527:
		lex.cs = 527
		goto _test_eof
	_test_eof528:
		lex.cs = 528
		goto _test_eof
	_test_eof529:
		lex.cs = 529
		goto _test_eof
	_test_eof530:
		lex.cs = 530
		goto _test_eof
	_test_eof531:
		lex.cs = 531
		goto _test_eof
	_test_eof532:
		lex.cs = 532
		goto _test_eof
	_test_eof533:
		lex.cs = 533
		goto _test_eof
	_test_eof534:
		lex.cs = 534
		goto _test_eof
	_test_eof535:
		lex.cs = 535
		goto _test_eof
	_test_eof536:
		lex.cs = 536
		goto _test_eof
	_test_eof537:
		lex.cs = 537
		goto _test_eof
	_test_eof538:
		lex.cs = 538
		goto _test_eof
	_test_eof539:
		lex.cs = 539
		goto _test_eof
	_test_eof540:
		lex.cs = 540
		goto _test_eof
	_test_eof541:
		lex.cs = 541
		goto _test_eof
	_test_eof542:
		lex.cs = 542
		goto _test_eof
	_test_eof139:
		lex.cs = 139
		goto _test_eof
	_test_eof543:
		lex.cs = 543
		goto _test_eof
	_test_eof544:
		lex.cs = 544
		goto _test_eof
	_test_eof545:
		lex.cs = 545
		goto _test_eof
	_test_eof140:
		lex.cs = 140
		goto _test_eof
	_test_eof546:
		lex.cs = 546
		goto _test_eof
	_test_eof547:
		lex.cs = 547
		goto _test_eof
	_test_eof548:
		lex.cs = 548
		goto _test_eof
	_test_eof549:
		lex.cs = 549
		goto _test_eof
	_test_eof550:
		lex.cs = 550
		goto _test_eof
	_test_eof551:
		lex.cs = 551
		goto _test_eof
	_test_eof552:
		lex.cs = 552
		goto _test_eof
	_test_eof141:
		lex.cs = 141
		goto _test_eof
	_test_eof553:
		lex.cs = 553
		goto _test_eof
	_test_eof554:
		lex.cs = 554
		goto _test_eof
	_test_eof555:
		lex.cs = 555
		goto _test_eof
	_test_eof556:
		lex.cs = 556
		goto _test_eof
	_test_eof557:
		lex.cs = 557
		goto _test_eof
	_test_eof558:
		lex.cs = 558
		goto _test_eof
	_test_eof142:
		lex.cs = 142
		goto _test_eof
	_test_eof143:
		lex.cs = 143
		goto _test_eof
	_test_eof559:
		lex.cs = 559
		goto _test_eof
	_test_eof560:
		lex.cs = 560
		goto _test_eof
	_test_eof561:
		lex.cs = 561
		goto _test_eof
	_test_eof562:
		lex.cs = 562
		goto _test_eof
	_test_eof563:
		lex.cs = 563
		goto _test_eof
	_test_eof564:
		lex.cs = 564
		goto _test_eof
	_test_eof144:
		lex.cs = 144
		goto _test_eof
	_test_eof145:
		lex.cs = 145
		goto _test_eof
	_test_eof565:
		lex.cs = 565
		goto _test_eof
	_test_eof566:
		lex.cs = 566
		goto _test_eof
	_test_eof567:
		lex.cs = 567
		goto _test_eof
	_test_eof568:
		lex.cs = 568
		goto _test_eof
	_test_eof569:
		lex.cs = 569
		goto _test_eof
	_test_eof570:
		lex.cs = 570
		goto _test_eof
	_test_eof571:
		lex.cs = 571
		goto _test_eof
	_test_eof572:
		lex.cs = 572
		goto _test_eof
	_test_eof573:
		lex.cs = 573
		goto _test_eof
	_test_eof574:
		lex.cs = 574
		goto _test_eof
	_test_eof575:
		lex.cs = 575
		goto _test_eof
	_test_eof146:
		lex.cs = 146
		goto _test_eof
	_test_eof576:
		lex.cs = 576
		goto _test_eof
	_test_eof147:
		lex.cs = 147
		goto _test_eof
	_test_eof148:
		lex.cs = 148
		goto _test_eof
	_test_eof577:
		lex.cs = 577
		goto _test_eof
	_test_eof578:
		lex.cs = 578
		goto _test_eof
	_test_eof579:
		lex.cs = 579
		goto _test_eof
	_test_eof580:
		lex.cs = 580
		goto _test_eof
	_test_eof581:
		lex.cs = 581
		goto _test_eof
	_test_eof582:
		lex.cs = 582
		goto _test_eof
	_test_eof583:
		lex.cs = 583
		goto _test_eof
	_test_eof584:
		lex.cs = 584
		goto _test_eof
	_test_eof149:
		lex.cs = 149
		goto _test_eof
	_test_eof150:
		lex.cs = 150
		goto _test_eof
	_test_eof585:
		lex.cs = 585
		goto _test_eof
	_test_eof151:
		lex.cs = 151
		goto _test_eof
	_test_eof586:
		lex.cs = 586
		goto _test_eof
	_test_eof152:
		lex.cs = 152
		goto _test_eof
	_test_eof587:
		lex.cs = 587
		goto _test_eof
	_test_eof588:
		lex.cs = 588
		goto _test_eof
	_test_eof589:
		lex.cs = 589
		goto _test_eof
	_test_eof590:
		lex.cs = 590
		goto _test_eof
	_test_eof153:
		lex.cs = 153
		goto _test_eof
	_test_eof591:
		lex.cs = 591
		goto _test_eof
	_test_eof592:
		lex.cs = 592
		goto _test_eof
	_test_eof593:
		lex.cs = 593
		goto _test_eof
	_test_eof154:
		lex.cs = 154
		goto _test_eof
	_test_eof594:
		lex.cs = 594
		goto _test_eof
	_test_eof595:
		lex.cs = 595
		goto _test_eof
	_test_eof596:
		lex.cs = 596
		goto _test_eof
	_test_eof597:
		lex.cs = 597
		goto _test_eof
	_test_eof155:
		lex.cs = 155
		goto _test_eof
	_test_eof598:
		lex.cs = 598
		goto _test_eof
	_test_eof599:
		lex.cs = 599
		goto _test_eof
	_test_eof600:
		lex.cs = 600
		goto _test_eof
	_test_eof601:
		lex.cs = 601
		goto _test_eof
	_test_eof156:
		lex.cs = 156
		goto _test_eof
	_test_eof602:
		lex.cs = 602
		goto _test_eof
	_test_eof603:
		lex.cs = 603
		goto _test_eof
	_test_eof604:
		lex.cs = 604
		goto _test_eof
	_test_eof605:
		lex.cs = 605
		goto _test_eof
	_test_eof606:
		lex.cs = 606
		goto _test_eof

	_test_eof:
		{
		}
		if (lex.p) == eof {
			switch lex.cs {
			case 158:
				goto tr244
			case 1:
				goto tr0
			case 159:
				goto tr245
			case 161:
				goto tr250
			case 162:
				goto tr252
			case 163:
				goto tr250
			case 164:
				goto tr250
			case 165:
				goto tr258
			case 2:
				goto tr4
			case 3:
				goto tr4
			case 4:
				goto tr4
			case 166:
				goto tr261
			case 5:
				goto tr4
			case 168:
				goto tr315
			case 169:
				goto tr317
			case 6:
				goto tr10
			case 170:
				goto tr321
			case 171:
				goto tr322
			case 172:
				goto tr324
			case 173:
				goto tr326
			case 7:
				goto tr12
			case 8:
				goto tr12
			case 9:
				goto tr12
			case 10:
				goto tr12
			case 174:
				goto tr327
			case 175:
				goto tr332
			case 176:
				goto tr335
			case 177:
				goto tr339
			case 178:
				goto tr332
			case 179:
				goto tr322
			case 180:
				goto tr342
			case 181:
				goto tr322
			case 182:
				goto tr321
			case 183:
				goto tr352
			case 184:
				goto tr352
			case 185:
				goto tr352
			case 11:
				goto tr19
			case 186:
				goto tr352
			case 12:
				goto tr19
			case 187:
				goto tr321
			case 13:
				goto tr27
			case 14:
				goto tr27
			case 188:
				goto tr322
			case 15:
				goto tr31
			case 16:
				goto tr31
			case 17:
				goto tr31
			case 18:
				goto tr31
			case 19:
				goto tr31
			case 20:
				goto tr31
			case 21:
				goto tr31
			case 22:
				goto tr31
			case 23:
				goto tr31
			case 24:
				goto tr31
			case 25:
				goto tr31
			case 26:
				goto tr31
			case 27:
				goto tr31
			case 28:
				goto tr31
			case 29:
				goto tr31
			case 30:
				goto tr31
			case 31:
				goto tr31
			case 32:
				goto tr31
			case 33:
				goto tr31
			case 34:
				goto tr31
			case 35:
				goto tr31
			case 36:
				goto tr31
			case 37:
				goto tr31
			case 38:
				goto tr31
			case 39:
				goto tr31
			case 40:
				goto tr31
			case 41:
				goto tr31
			case 42:
				goto tr31
			case 43:
				goto tr31
			case 44:
				goto tr31
			case 45:
				goto tr31
			case 46:
				goto tr31
			case 47:
				goto tr31
			case 48:
				goto tr31
			case 49:
				goto tr31
			case 50:
				goto tr31
			case 51:
				goto tr31
			case 52:
				goto tr31
			case 53:
				goto tr31
			case 54:
				goto tr31
			case 55:
				goto tr31
			case 56:
				goto tr31
			case 57:
				goto tr31
			case 58:
				goto tr31
			case 59:
				goto tr31
			case 60:
				goto tr31
			case 61:
				goto tr31
			case 62:
				goto tr31
			case 63:
				goto tr31
			case 64:
				goto tr31
			case 65:
				goto tr31
			case 66:
				goto tr31
			case 67:
				goto tr31
			case 68:
				goto tr31
			case 69:
				goto tr31
			case 189:
				goto tr322
			case 190:
				goto tr357
			case 191:
				goto tr322
			case 192:
				goto tr322
			case 193:
				goto tr322
			case 70:
				goto tr31
			case 194:
				goto tr366
			case 71:
				goto tr27
			case 72:
				goto tr27
			case 195:
				goto tr366
			case 73:
				goto tr98
			case 196:
				goto tr322
			case 74:
				goto tr31
			case 75:
				goto tr31
			case 76:
				goto tr31
			case 197:
				goto tr370
			case 198:
				goto tr366
			case 199:
				goto tr370
			case 77:
				goto tr109
			case 78:
				goto tr27
			case 200:
				goto tr376
			case 79:
				goto tr27
			case 201:
				goto tr377
			case 80:
				goto tr27
			case 202:
				goto tr378
			case 203:
				goto tr322
			case 204:
				goto tr322
			case 81:
				goto tr31
			case 82:
				goto tr31
			case 83:
				goto tr31
			case 84:
				goto tr31
			case 205:
				goto tr380
			case 206:
				goto tr382
			case 85:
				goto tr123
			case 207:
				goto tr322
			case 208:
				goto tr386
			case 86:
				goto tr27
			case 87:
				goto tr27
			case 88:
				goto tr27
			case 89:
				goto tr27
			case 209:
				goto tr388
			case 90:
				goto tr27
			case 91:
				goto tr27
			case 92:
				goto tr27
			case 93:
				goto tr27
			case 210:
				goto tr389
			case 211:
				goto tr322
			case 212:
				goto tr393
			case 213:
				goto tr322
			case 214:
				goto tr397
			case 215:
				goto tr322
			case 94:
				goto tr31
			case 216:
				goto tr402
			case 217:
				goto tr404
			case 95:
				goto tr140
			case 218:
				goto tr405
			case 219:
				goto tr407
			case 220:
				goto tr27
			case 96:
				goto tr27
			case 221:
				goto tr413
			case 222:
				goto tr407
			case 223:
				goto tr407
			case 224:
				goto tr407
			case 225:
				goto tr407
			case 226:
				goto tr407
			case 227:
				goto tr407
			case 228:
				goto tr407
			case 229:
				goto tr407
			case 230:
				goto tr407
			case 231:
				goto tr407
			case 232:
				goto tr407
			case 97:
				goto tr143
			case 98:
				goto tr143
			case 233:
				goto tr407
			case 234:
				goto tr407
			case 235:
				goto tr407
			case 236:
				goto tr407
			case 237:
				goto tr407
			case 238:
				goto tr407
			case 239:
				goto tr407
			case 240:
				goto tr407
			case 241:
				goto tr407
			case 242:
				goto tr407
			case 243:
				goto tr407
			case 244:
				goto tr407
			case 245:
				goto tr407
			case 246:
				goto tr407
			case 247:
				goto tr407
			case 248:
				goto tr407
			case 249:
				goto tr407
			case 250:
				goto tr407
			case 251:
				goto tr407
			case 252:
				goto tr407
			case 253:
				goto tr407
			case 254:
				goto tr407
			case 255:
				goto tr407
			case 256:
				goto tr407
			case 257:
				goto tr407
			case 258:
				goto tr407
			case 259:
				goto tr407
			case 260:
				goto tr407
			case 261:
				goto tr407
			case 262:
				goto tr407
			case 263:
				goto tr407
			case 264:
				goto tr407
			case 265:
				goto tr407
			case 266:
				goto tr407
			case 267:
				goto tr407
			case 268:
				goto tr407
			case 269:
				goto tr407
			case 270:
				goto tr407
			case 271:
				goto tr407
			case 272:
				goto tr407
			case 273:
				goto tr407
			case 274:
				goto tr407
			case 275:
				goto tr407
			case 276:
				goto tr407
			case 277:
				goto tr407
			case 278:
				goto tr407
			case 279:
				goto tr407
			case 280:
				goto tr407
			case 281:
				goto tr489
			case 282:
				goto tr407
			case 283:
				goto tr407
			case 284:
				goto tr407
			case 285:
				goto tr407
			case 286:
				goto tr407
			case 287:
				goto tr407
			case 288:
				goto tr407
			case 289:
				goto tr407
			case 290:
				goto tr407
			case 291:
				goto tr407
			case 292:
				goto tr407
			case 293:
				goto tr407
			case 294:
				goto tr407
			case 295:
				goto tr407
			case 296:
				goto tr510
			case 297:
				goto tr407
			case 298:
				goto tr407
			case 299:
				goto tr407
			case 300:
				goto tr407
			case 301:
				goto tr407
			case 302:
				goto tr407
			case 303:
				goto tr407
			case 304:
				goto tr407
			case 305:
				goto tr407
			case 306:
				goto tr407
			case 307:
				goto tr407
			case 308:
				goto tr407
			case 309:
				goto tr407
			case 310:
				goto tr407
			case 311:
				goto tr407
			case 99:
				goto tr143
			case 100:
				goto tr143
			case 101:
				goto tr143
			case 102:
				goto tr143
			case 103:
				goto tr143
			case 104:
				goto tr143
			case 105:
				goto tr143
			case 106:
				goto tr143
			case 312:
				goto tr526
			case 107:
				goto tr170
			case 108:
				goto tr170
			case 109:
				goto tr170
			case 110:
				goto tr170
			case 111:
				goto tr170
			case 313:
				goto tr526
			case 112:
				goto tr170
			case 113:
				goto tr170
			case 114:
				goto tr170
			case 115:
				goto tr170
			case 116:
				goto tr170
			case 117:
				goto tr170
			case 118:
				goto tr170
			case 314:
				goto tr407
			case 315:
				goto tr407
			case 316:
				goto tr407
			case 317:
				goto tr407
			case 318:
				goto tr407
			case 319:
				goto tr407
			case 320:
				goto tr407
			case 321:
				goto tr407
			case 322:
				goto tr407
			case 323:
				goto tr407
			case 324:
				goto tr407
			case 325:
				goto tr407
			case 326:
				goto tr543
			case 327:
				goto tr407
			case 328:
				goto tr407
			case 329:
				goto tr547
			case 330:
				goto tr407
			case 331:
				goto tr407
			case 332:
				goto tr407
			case 333:
				goto tr407
			case 334:
				goto tr407
			case 335:
				goto tr407
			case 336:
				goto tr407
			case 337:
				goto tr407
			case 338:
				goto tr407
			case 339:
				goto tr407
			case 340:
				goto tr407
			case 341:
				goto tr407
			case 342:
				goto tr407
			case 343:
				goto tr407
			case 344:
				goto tr407
			case 345:
				goto tr407
			case 346:
				goto tr407
			case 347:
				goto tr407
			case 348:
				goto tr407
			case 349:
				goto tr407
			case 350:
				goto tr407
			case 351:
				goto tr407
			case 352:
				goto tr407
			case 353:
				goto tr407
			case 354:
				goto tr579
			case 355:
				goto tr407
			case 356:
				goto tr407
			case 357:
				goto tr407
			case 358:
				goto tr407
			case 359:
				goto tr407
			case 360:
				goto tr407
			case 361:
				goto tr407
			case 362:
				goto tr407
			case 363:
				goto tr407
			case 364:
				goto tr407
			case 365:
				goto tr407
			case 366:
				goto tr407
			case 367:
				goto tr407
			case 368:
				goto tr407
			case 369:
				goto tr407
			case 370:
				goto tr407
			case 371:
				goto tr407
			case 372:
				goto tr407
			case 373:
				goto tr407
			case 374:
				goto tr407
			case 375:
				goto tr407
			case 376:
				goto tr407
			case 377:
				goto tr407
			case 378:
				goto tr407
			case 379:
				goto tr407
			case 380:
				goto tr407
			case 381:
				goto tr407
			case 382:
				goto tr407
			case 383:
				goto tr407
			case 384:
				goto tr407
			case 385:
				goto tr407
			case 386:
				goto tr407
			case 387:
				goto tr407
			case 388:
				goto tr407
			case 389:
				goto tr407
			case 390:
				goto tr407
			case 391:
				goto tr407
			case 392:
				goto tr407
			case 393:
				goto tr407
			case 394:
				goto tr622
			case 119:
				goto tr27
			case 395:
				goto tr624
			case 396:
				goto tr407
			case 397:
				goto tr407
			case 398:
				goto tr407
			case 399:
				goto tr407
			case 400:
				goto tr407
			case 401:
				goto tr407
			case 402:
				goto tr407
			case 403:
				goto tr407
			case 404:
				goto tr407
			case 405:
				goto tr637
			case 120:
				goto tr183
			case 121:
				goto tr183
			case 122:
				goto tr183
			case 123:
				goto tr183
			case 406:
				goto tr407
			case 407:
				goto tr407
			case 408:
				goto tr407
			case 409:
				goto tr407
			case 410:
				goto tr407
			case 411:
				goto tr407
			case 412:
				goto tr645
			case 124:
				goto tr188
			case 125:
				goto tr188
			case 126:
				goto tr188
			case 127:
				goto tr188
			case 413:
				goto tr407
			case 414:
				goto tr407
			case 415:
				goto tr407
			case 416:
				goto tr407
			case 417:
				goto tr651
			case 128:
				goto tr193
			case 129:
				goto tr193
			case 130:
				goto tr193
			case 131:
				goto tr193
			case 418:
				goto tr407
			case 419:
				goto tr407
			case 420:
				goto tr407
			case 421:
				goto tr407
			case 422:
				goto tr407
			case 423:
				goto tr407
			case 424:
				goto tr407
			case 425:
				goto tr407
			case 426:
				goto tr407
			case 427:
				goto tr407
			case 428:
				goto tr407
			case 429:
				goto tr666
			case 430:
				goto tr407
			case 431:
				goto tr407
			case 432:
				goto tr407
			case 433:
				goto tr407
			case 434:
				goto tr407
			case 435:
				goto tr407
			case 436:
				goto tr407
			case 437:
				goto tr407
			case 438:
				goto tr407
			case 439:
				goto tr407
			case 440:
				goto tr407
			case 441:
				goto tr407
			case 442:
				goto tr407
			case 443:
				goto tr407
			case 444:
				goto tr407
			case 445:
				goto tr407
			case 446:
				goto tr407
			case 447:
				goto tr407
			case 448:
				goto tr407
			case 449:
				goto tr407
			case 450:
				goto tr407
			case 451:
				goto tr407
			case 452:
				goto tr407
			case 453:
				goto tr407
			case 454:
				goto tr407
			case 455:
				goto tr407
			case 456:
				goto tr407
			case 457:
				goto tr407
			case 458:
				goto tr407
			case 459:
				goto tr407
			case 460:
				goto tr407
			case 461:
				goto tr407
			case 462:
				goto tr407
			case 463:
				goto tr407
			case 464:
				goto tr407
			case 465:
				goto tr407
			case 466:
				goto tr407
			case 467:
				goto tr407
			case 468:
				goto tr407
			case 469:
				goto tr407
			case 470:
				goto tr712
			case 132:
				goto tr198
			case 133:
				goto tr198
			case 134:
				goto tr198
			case 135:
				goto tr198
			case 136:
				goto tr198
			case 137:
				goto tr198
			case 471:
				goto tr713
			case 472:
				goto tr714
			case 138:
				goto tr210
			case 473:
				goto tr322
			case 474:
				goto tr407
			case 475:
				goto tr407
			case 476:
				goto tr407
			case 477:
				goto tr407
			case 478:
				goto tr407
			case 479:
				goto tr407
			case 480:
				goto tr407
			case 481:
				goto tr407
			case 482:
				goto tr407
			case 483:
				goto tr407
			case 484:
				goto tr407
			case 485:
				goto tr407
			case 486:
				goto tr407
			case 487:
				goto tr407
			case 488:
				goto tr407
			case 489:
				goto tr407
			case 490:
				goto tr407
			case 491:
				goto tr407
			case 492:
				goto tr407
			case 493:
				goto tr407
			case 494:
				goto tr407
			case 495:
				goto tr407
			case 496:
				goto tr407
			case 497:
				goto tr407
			case 498:
				goto tr407
			case 499:
				goto tr407
			case 500:
				goto tr407
			case 501:
				goto tr407
			case 502:
				goto tr407
			case 503:
				goto tr407
			case 504:
				goto tr407
			case 505:
				goto tr407
			case 506:
				goto tr407
			case 507:
				goto tr407
			case 508:
				goto tr407
			case 509:
				goto tr407
			case 510:
				goto tr407
			case 511:
				goto tr407
			case 512:
				goto tr407
			case 513:
				goto tr407
			case 514:
				goto tr407
			case 515:
				goto tr407
			case 516:
				goto tr407
			case 517:
				goto tr407
			case 518:
				goto tr407
			case 519:
				goto tr407
			case 520:
				goto tr407
			case 521:
				goto tr407
			case 522:
				goto tr407
			case 523:
				goto tr407
			case 524:
				goto tr407
			case 525:
				goto tr407
			case 526:
				goto tr407
			case 527:
				goto tr407
			case 528:
				goto tr407
			case 529:
				goto tr407
			case 530:
				goto tr407
			case 531:
				goto tr407
			case 532:
				goto tr407
			case 533:
				goto tr407
			case 534:
				goto tr407
			case 535:
				goto tr407
			case 536:
				goto tr407
			case 537:
				goto tr407
			case 538:
				goto tr407
			case 539:
				goto tr322
			case 541:
				goto tr798
			case 542:
				goto tr800
			case 139:
				goto tr212
			case 543:
				goto tr804
			case 544:
				goto tr804
			case 545:
				goto tr804
			case 140:
				goto tr214
			case 546:
				goto tr807
			case 548:
				goto tr811
			case 549:
				goto tr812
			case 550:
				goto tr816
			case 552:
				goto tr824
			case 553:
				goto tr826
			case 554:
				goto tr827
			case 555:
				goto tr831
			case 556:
				goto tr824
			case 557:
				goto tr831
			case 559:
				goto tr843
			case 560:
				goto tr844
			case 561:
				goto tr848
			case 562:
				goto tr848
			case 563:
				goto tr848
			case 565:
				goto tr861
			case 566:
				goto tr862
			case 567:
				goto tr866
			case 568:
				goto tr866
			case 569:
				goto tr866
			case 571:
				goto tr871
			case 573:
				goto tr878
			case 574:
				goto tr880
			case 575:
				goto tr878
			case 146:
				goto tr224
			case 576:
				goto tr878
			case 147:
				goto tr224
			case 148:
				goto tr224
			case 577:
				goto tr883
			case 579:
				goto tr893
			case 580:
				goto tr894
			case 581:
				goto tr895
			case 582:
				goto tr897
			case 583:
				goto tr898
			case 584:
				goto tr898
			case 149:
				goto tr228
			case 150:
				goto tr228
			case 585:
				goto tr898
			case 151:
				goto tr228
			case 586:
				goto tr898
			case 152:
				goto tr228
			case 587:
				goto tr898
			case 588:
				goto tr903
			case 590:
				goto tr906
			case 153:
				goto tr233
			case 592:
				goto tr911
			case 593:
				goto tr913
			case 154:
				goto tr236
			case 594:
				goto tr917
			case 596:
				goto tr922
			case 597:
				goto tr924
			case 155:
				goto tr238
			case 598:
				goto tr928
			case 600:
				goto tr933
			case 601:
				goto tr935
			case 156:
				goto tr240
			case 602:
				goto tr939
			case 604:
				goto tr943
			case 605:
				goto tr944
			case 606:
				goto tr948
			}
		}

	_out:
		{
		}
	}

	// line internal/php8/scanner.rl:544

	tkn.Value = lex.data[lex.ts:lex.te]
	tkn.ID = token.ID(tok)

	return tkn
}

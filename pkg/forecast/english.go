package forecast

// The words of the built-in algorithms in the language their definitions are not written in: the descriptions, the calculation and the
// parameters are written in Chinese beside the code (registry.go, methods.go), the cost and the history needed in English (notes). The
// pages show the language of the user. A test fails when an algorithm or a parameter is added without both.

// englishWords is the description and the calculation of one built-in algorithm.
type englishWords struct {
	description string
	method      string
}

var englishAlgorithms = map[string]englishWords{
	"naive": {
		"Persistence: the last observed value is the forecast of every step ahead; the floor every algorithm is compared with.",
		"Calculation: take the last observation y(T) of the history as the forecast of every later step: ŷ(T+h) = y(T), h = 1…H. No parameters, no training, every forecast point is the same.\n" +
			"Meaning: the lowest reference (baseline) of all algorithms. An algorithm whose error is not smaller has no reason to exist, and promotion asks a candidate to beat it on the same origins and windows. It is hard to beat while the load changes slowly; with a clear daily cycle or a sudden change it stays on the last value and gets worse the further ahead it looks.\n" +
			"Basis: only the last observation is used, so the forecast depends on the most recent sample alone; a longer history changes nothing, and it cannot run on less than one sample.",
	},
	"seasonal_naive": {
		"Seasonal persistence: repeats the value one season earlier; needs at least one full season of history.",
		"Calculation: repeat the value of one season ago: ŷ(T+h) = y(T+h−m), where m is the season (for example the steps of one day). At least one full season of history is needed.\n" +
			"Meaning: the baseline for a load with a clear daily or weekly cycle; it follows the shape better than naive but not a change of level.",
	},
	"ewma": {
		"Exponentially weighted moving average: the smoothed level carried forward; a cheap statistical baseline.",
		"Calculation: exponentially weighted moving average, level ℓ(t) = α·y(t) + (1−α)·ℓ(t−1), forecast ŷ(T+h) = ℓ(T); the larger α, the closer to the latest observations.\n" +
			"Meaning: a cheap statistical baseline that filters short noise and models neither trend nor season.",
	},
	"damped_trend": {
		"Short-window trend with damping: the level is an EWMA, the slope is the median of the pairwise slopes of the recent window (insensitive to single spikes and sudden drops), the slope reaches over fewer and fewer steps so the forecast converges to a limit; a falling slope is not followed by default and the forecast stays within cap_ratio times the highest recent value. For slow climbs with sudden drops (memory, caches); it knows no cycle and cannot foresee a burst before it starts.",
		"Calculation: level ℓ is the EWMA of the history (coefficient alpha); slope b is the median of the slopes of all pairs of points in the last window_steps steps (Theil-Sen); forecast ŷ(T+h) = ℓ + b·(φ + φ² + … + φʰ) with damping φ, so it reaches at most ℓ + b·φ/(1−φ). A falling slope is followed only by down_share (default 0, carried flat); the forecast stays within cap_ratio times the highest value of the recent window and not below 0.\n" +
			"Meaning: loads that climb slowly with sudden drops (restarts, garbage collection), such as memory. The median slope is not pulled away by single spikes or one drop, damping lets the forecast approach a limit instead of running away, a few dozen samples are enough and no cycle is needed.\n" +
			"Basis: it says where a rise that has started will go; it cannot see a burst before it starts and knows no daily cycle. Bursts without warning need reserved capacity; periodic peaks need the seasonal algorithms (which may decide only with enough cycles of history).",
	},
	"hist_percentile": {
		"Decaying histogram percentile (the recommender of Kubernetes VPA and Google Autopilot): the history is weighted by exponential decay and a weighted percentile is carried forward; it does not model the future and is the safest for memory and OOM protection.",
		"Calculation: weight the history by exponential time decay (newer weighs more) and take the weighted p-th percentile as the forecast of every step ahead: ŷ(T+h) = Q_p(weighted history).\n" +
			"Meaning: what the recommenders of Kubernetes VPA and Google Autopilot do. It forecasts no change, only the level that was enough for that share of the past, which makes it the safest floor for memory and OOM protection.",
	},
	"holt_winters": {
		"Holt-Winters (the ETS family): level, optional damped trend, optional additive or multiplicative season; a smoothing coefficient of 0 is chosen on a small grid by the in-sample one-step error. The forecast is not below 0.",
		"Calculation: level ℓ, trend b (optionally damped by φ) and season s are updated point by point. Additive: ŷ(T+h) = ℓ(T) + Σφⁱ·b(T) + s(T+h−m); multiplicative: (ℓ(T) + Σφⁱ·b(T)) × s(T+h−m). A smoothing coefficient of 0 is chosen on a small grid by the in-sample one-step error; the forecast is not below 0.\n" +
			"Meaning: a steady choice when level, trend and season are all present; fast and explainable.",
	},
	"model_service": {
		"Model service: the history is sent over HTTP to an external time-series foundation model (such as Chronos-2 or TimesFM) for a forecast; the model does not run in the platform. A service of the finetune protocol can also be given this series at intervals to be fine-tuned with the parameters set here, and later forecasts use the tuned model; unitshub_* are read-only ready-made containers that forecast zero-shot only. When the service is unavailable or times out, this forecast fails and the other algorithms go on. Backtests and replayed scores use the pretrained model (never one tuned on data after the cut-off of the backtest); the effect of fine-tuning shows in the actual values that arrive later.",
		"Calculation: the history up to the forecast origin is sent over HTTP to an external model service, which returns the next H steps (the mean or a chosen quantile); negative values are cut to 0, and a wrong count or a value that is not a number fails the forecast. With a fine-tune interval the platform submits the recent data of this series to be tuned with the parameters here (mode, steps, learning rate, batch size, context length); once done, the service forecasts with the tuned model of the series. Tuning runs in the background and never blocks a forecast.\n" +
			"Meaning: foundation models are pretrained on very many series, forecast without training in the platform and know typical cycle shapes well; the price is one more external service (about 0.1 s, may be unavailable) and a model whose inside cannot be inspected. Backtests use the pretrained model; the effect of fine-tuning has to be seen in the actual values that arrive after the forecasts, a backtest cannot prove it.",
	},
	"theta": {
		"The Theta method (winner of the M3 competition): the exponentially smoothed level plus half the slope of the linear trend as drift; hard to beat on short noisy series. With a season the series is decomposed classically first. The forecast is not below 0.",
		"Calculation: the exponentially smoothed level ℓ(T) plus half the slope b of the linear trend as the drift of each step: ŷ(T+h) = ℓ(T) + (b/2)·h; with a season the series is decomposed first and the season is put back after forecasting. The forecast is not below 0.\n" +
			"Meaning: the winner of the M3 competition, hard to beat on short noisy series.",
	},
	"mstl": {
		"Multiple seasonal decomposition (MSTL): the series is split into a trend and a daily and a weekly component, the deseasonalised series is forecast with Theta and the components are added back. For loads with both a daily and a weekly cycle. Unlike the paper, each component has a fixed shape (the mean of each position over all cycles, three rounds until the two agree), not a LOESS shape that drifts. The forecast is not below 0.",
		"Calculation: split the series into trend and a daily and a weekly component: y(t) = trend + S_day(t mod day) + S_week(t mod week) + remainder. Each component is the mean of its position over all cycles (after removing the trend and the other component, three rounds until they agree, then centred to sum to 0); the deseasonalised series is forecast with Theta and the components are added back: ŷ(T+h) = Θ(y − S_day − S_week)(h) + S_day((T+h) mod day) + S_week((T+h) mod week). The forecast is not below 0.\n" +
			"Meaning: when the load has a daily and a weekly cycle (working days differ from weekends), algorithms that look at the day only (seasonal_naive with a one-day season, Holt-Winters) go wrong across weekends; this one restores both.\n" +
			"Basis: the components have a fixed shape that does not drift (the paper uses LOESS); at least two full cycles of the longest season are needed, so a weekly season needs two weeks of data.",
	},
	"seasonal_profile": {
		"Seasonal profile percentile: the history is put in buckets of weekday and time of day, and a time-decayed percentile (P90, P95) of a bucket is the forecast of that time: the percentile recommender of VPA and Autopilot with a clock. A nine o'clock peak is forecast as a nine o'clock peak and a Sunday night as a quiet night; one unusual day is one vote among many, not copied as seasonal_naive does. A bucket with too few samples falls back to the same time of every day, then to the percentile of the whole history.",
		"Calculation: each sample goes into the bucket of its weekday and time of day (bucket_minutes long; the clock is UTC plus utc_offset_minutes), weighted by time decay (half_life_days); the forecast of T+h is the weighted percentile of its bucket, ŷ(T+h) = Q_p(bucket(T+h)), times (1+margin). A bucket with fewer than min_samples_per_bucket samples falls back to the same time of every day, then to the weighted percentile of the whole history.\n" +
			"Meaning: the percentile recommender of VPA and Autopilot with a clock. hist_percentile is a flat line that does not know about nine o'clock; seasonal_naive copies one value from a season ago, so one unusual day is repeated. Here every day takes part, an unusual one is one vote, and the percentile (90, 95) keeps the line above the usual peaks.\n" +
			"Basis: telling weekdays apart needs at least two weeks of history, with less it behaves like hist_percentile; it forecasts no trend, so a lasting rise of the level is caught only as fast as the half-life allows (turn on reset_on_change for a step caused by a release).",
	},
	"peak_envelope": {
		"Peak envelope trend: a rolling maximum forms the envelope, a robust line (Theil-Sen, the median of all pairwise slopes) is fitted and extended; it forecasts the peaks, not the mean. For the memory working set, a sawtooth on a slow climb (leaks, growing caches), which mean-based algorithms underestimate. The forecast is not below the current envelope nor negative, and the time until the envelope reaches a limit can be computed.",
		"Calculation: envelope e(t) = the maximum of the last envelope_window_steps steps (only before t); a line is fitted to it with Theil-Sen: slope = median of all pairwise slopes, intercept = median of e(t) − slope·t (at most 300 points); forecast ŷ(T+h) = intercept + slope·(T+h). By default a falling slope is treated as flat and the forecast is not below the current envelope (allow_decline=false), not below 0, times (1+margin).\n" +
			"Meaning: a memory working set is a sawtooth (grows, is reclaimed) on a slow rise (leak, cache growth). Mean-based algorithms forecast the middle of the teeth and underestimate the next peak; this forecasts the peak line and can say when it reaches a limit (TimeToLimit: when the line meets a given limit).\n" +
			"Basis: Theil-Sen is insensitive to a few odd peaks and to the collapse after a restart (least squares would be pulled away); the window must be longer than one tooth, or the envelope is still a sawtooth; it forecasts peaks, so its accuracy is not comparable with a mean forecast. The time to the limit is only a function of the algorithm package so far and is not shown on a page or in the OOM explanation.",
	},
	"combination": {
		"Combined forecast: the forecasts of several algorithms are put together, the median of each step or a mean weighted by the inverse of each member's recent error. Combinations of different kinds of models are hard to beat with one model (the M4 competition): a member that errs in one direction is offset by the others, and nothing is trained. Members run with their default parameters, so only algorithms without a required parameter can be chosen; it is backtested, scored and promoted like any other algorithm and is not better by assumption.",
		"Calculation: each member (members, with its default parameters) forecasts on its own; with mode=median each step is the median of the member forecasts; with mode=inverse_error the mean absolute error e_k of each member over the last error_windows forecast horizons gives the weight w_k = 1/(e_k + ε) and the forecast is Σ w_k·ŷ_k ÷ Σ w_k. Without enough history to measure errors the weights are equal; a member without enough history is left out.\n" +
			"Meaning: combinations of different kinds of models are hard to beat with one model in forecasting competitions (M4): what one member gets wrong in a direction the others offset. No training.\n" +
			"Basis: the weights come only from the rolling error on this history (nothing after the origin); it reads neither the promotion state of the platform nor the parameters set for members on the algorithm page, and is backtested, scored and promoted like any other. Members must be algorithms without required parameters.",
	},
	"random_forest": {
		"Random forest: the mean of regression trees trained on bootstrap samples and random feature subsets, with lag, calendar and covariate-lag features, forecasting step by step; the random seed is fixed so results repeat. Trees cannot forecast beyond the range of the training targets.",
		"",
	},
	"knn": {
		"K nearest neighbours (analogue windows): the recent window is compared with every window of the same length in the history and what followed the K most similar ones is averaged by weight; windows can be taken relative to their mean so shapes seen at low load still match. The K windows are at least one window apart (exclusion zone), so shifted copies of one event are not counted K times; optionally only windows ending at the same time of day are compared.",
		"",
	},
	"ridge_ar": {
		"Ridge autoregression: lagged values and optional calendar features, forecasting step by step, with standardised features and target.",
		"",
	},
	"gbdt": {
		"Gradient boosted regression trees: lag and calendar features, histogram splits, forecasting step by step; squared-error or quantile (pinball) objective. Trees cannot forecast beyond the range of the training targets.",
		"",
	},
}

// englishParams holds the description of every parameter, by algorithm id and parameter name; a key with no algorithm holds for every
// algorithm that has the parameter and none of its own.
var englishParams = map[string]string{
	"seasonal_naive.season_length_steps": "Length of the season in sampling steps; do not assume 24 = one day. One day = 86400 s / step in seconds.",
	"ewma.alpha":                         "Smoothing coefficient, in (0,1]; the larger, the closer to the latest value. Give this or span, not both.",
	"ewma.span":                          "Smoothing given as a span: alpha = 2/(span+1). 0 means unused (alpha holds); the two cannot be given together.",
	"ewma.bias_correction":               "Bias correction: weights of (1-alpha)^age divided by their sum instead of starting at the first observation, so a short history depends less on its first value.",

	"damped_trend.alpha":        "EWMA coefficient of the level, in (0,1]; the larger, the closer to the latest value.",
	"damped_trend.window_steps": "How many recent steps the slope is taken from. Shorter reacts sooner to a rise that has started and is noisier; convert by the sampling step (12 steps of 30 s are 6 minutes). Also the least number of samples.",
	"damped_trend.damping":      "Damping φ: the slope is multiplied by φ at every step ahead, so the forecast reaches at most level + slope·φ/(1−φ). 1 means no damping (a straight line that keeps rising); smaller converges sooner.",
	"damped_trend.down_share":   "How much of a falling slope is followed: 0 = none (the forecast stays level, capacity is given back slowly), 1 = all. When to scale down is the decision's business, so the default does not push.",
	"damped_trend.cap_ratio":    "The forecast does not exceed this multiple of the highest value of the recent window, so a steep short slope is not extended far.",

	"hist_percentile.percentile":      "Which percentile, for example 95 or 99; higher is more cautious.",
	"hist_percentile.half_life_hours": "Half-life: a sample this old weighs half; 0 means no decay. CPU often uses 12–24 hours, memory 48 hours.",
	"hist_percentile.safety_margin":   "Safety margin: the result is multiplied by (1+margin).",

	"random_forest.lags":                  "Number of lagged steps; only values before the target step are used.",
	"random_forest.calendar_features":     "Whether to add sine and cosine features of the UTC daily and weekly cycles.",
	"random_forest.n_estimators":          "Number of trees.",
	"random_forest.max_depth":             "Largest depth of a tree.",
	"random_forest.min_samples_leaf":      "Fewest samples in a leaf.",
	"random_forest.feature_ratio":         "Share of the features each tree may split on.",
	"random_forest.sample_ratio":          "Share of the samples drawn for each tree.",
	"random_forest.training_window_steps": "Train on this many of the latest samples; 0 = the whole history.",
	"random_forest.covariate_lags":        "How many recent steps of each covariate are features (only values before the target step); ignored without covariates.",
	"random_forest.seed":                  "Random seed; with it fixed the same history gives the same forecast.",

	"knn.window":                 "Length of the compared window.",
	"knn.k":                      "How many of the most similar windows are used.",
	"knn.normalize":              "relative = a window is divided by its own mean before comparing and scaled back to the current level; none = raw values are compared.",
	"knn.exclusion":              "Exclusion zone: window = the chosen windows are at least one window apart, K different events (about K × window of history needed); none = no limit, the closest windows may be shifted copies of one event (the behaviour before version 2).",
	"knn.same_time_of_day":       "Compare only with windows ending at the same time of day (UTC) as the current one, for shapes tied to a time of day; fewer candidates, so more history is needed.",
	"knn.time_tolerance_minutes": "Tolerance of the same time of day, used only with same_time_of_day=true; midnight wraps around.",

	"holt_winters.season_length_steps": "Season length in steps; 0 = no seasonal term. A seasonal term needs at least two full seasons.",
	"holt_winters.trend":               "Whether there is a trend term.",
	"holt_winters.damped":              "Whether the trend is damped, so a long horizon does not extend it for ever.",
	"holt_winters.alpha":               "Smoothing coefficient of the level; 0 = chosen automatically.",
	"holt_winters.beta":                "Smoothing coefficient of the trend; 0 = chosen automatically.",
	"holt_winters.gamma":               "Smoothing coefficient of the season; 0 = chosen automatically.",
	"holt_winters.seasonal_mode":       "Form of the season: additive = a fixed amount added at each position; multiplicative = scaled in proportion (for resources whose daily swing grows with the load). Multiplicative needs a history strictly above 0; a series that touches 0 is refused, use additive.",
	"holt_winters.damping_phi":         "Damping of the trend, used only with damped=true; smaller fades the trend faster, 1 = no damping.",
	"holt_winters.non_negative":        "Whether the forecast has a floor of 0: resources are never negative, while an additive trend can extend below 0.",

	"model_service.endpoint":                "Address of the model service, for example http://chronos:8000, without a trailing slash.",
	"model_service.protocol":                "Protocol of the service: finetune = the service of scripts/tsfm-eval/finetune (supports fine-tuning); unitshub_chronos, unitshub_timesfm = the ready-made containers of kingfs/unitshub (forecast only).",
	"model_service.api_key_env":             "Name of the environment variable of the platform process holding the access key, sent to the service as a Bearer key when forecasting; empty = the service needs none. The key itself is not stored in the parameters.",
	"model_service.timeout_seconds":         "Time limit of one forecast request.",
	"model_service.service_quantile":        "0 = the mean forecast of the service; 0.01 to 0.99 = that quantile of the service (0.9 = the actual value stays under the line, 0.4 = only 40% sure; any number, not only 0.5/0.9/0.95/0.99, which the service must be able to answer). Quantile forecasts are backtested by pinball loss and coverage.",
	"model_service.finetune_interval_hours": "Fine-tune interval: when the tuned model on the service is older than this, the platform submits the data again; 0 = never, the pretrained model is used. Only services of the finetune protocol support it. Tuning runs in the background; meanwhile forecasts use the old tuned model (or the pretrained one).",
	"model_service.finetune_mode":           "Fine-tune mode: full = all parameters; lora = low-rank adaptation (the server needs peft, without it the tuning fails).",
	"model_service.finetune_steps":          "Training steps of a fine-tune. More follows this series more closely, takes longer (about 1 s a step on CPU) and overfits more easily.",
	"model_service.finetune_learning_rate":  "Learning rate of a fine-tune. Tuning all parameters takes a small value (around 1e-5).",
	"model_service.finetune_batch_size":     "Windows used in each fine-tune step.",
	"model_service.finetune_context_length": "How many recent steps each training window of a fine-tune reads.",
	"model_service.finetune_min_points":     "A series is submitted for tuning only with at least this many points; tuning on less learns noise, so the pretrained model stays.",

	"theta.season_length_steps": "Season length in steps; 0 = no seasonal term, which needs at least two full seasons. An all-positive history is decomposed multiplicatively, otherwise additively.",
	"theta.alpha":               "Smoothing coefficient of the level; 0 = chosen by the in-sample one-step error.",

	"mstl.daily_season_steps":  "Steps of one day = 86400 / step in seconds (1440 for 1-minute steps, 288 for 5-minute steps).",
	"mstl.weekly_season_steps": "Steps of one week = 7 × the steps of a day; 0 = daily season only. Must be more than a day. A weekly season needs at least two weeks of history.",

	"seasonal_profile.percentile":             "Which percentile, for example 90 or 95; higher is more cautious.",
	"seasonal_profile.bucket_minutes":         "Length of a time bucket in minutes, a divisor of a day (1440): 60 = one bucket an hour, 15 = one every 15 minutes.",
	"seasonal_profile.by_weekday":             "Whether weekdays are told apart: true = Monday 9:00 and Saturday 9:00 are two buckets (each needs data of at least two weeks, otherwise the same time of every day); false = time of day only.",
	"seasonal_profile.half_life_days":         "Half-life: a sample this many days old weighs half; 0 means no decay.",
	"seasonal_profile.min_samples_per_bucket": "Fewest samples a bucket needs to be trusted; otherwise the next level is used (same time of every day, then the whole history).",
	"seasonal_profile.utc_offset_minutes":     "Offset from UTC in minutes, deciding which clock \"time of day\" and \"weekday\" mean. Default 480 (UTC+8, the zone of the platform); set the offset of your zone when deployed elsewhere.",
	"seasonal_profile.safety_margin":          "Safety margin: the result is multiplied by (1+margin).",

	"peak_envelope.envelope_window_steps": "Window of the rolling maximum in steps: longer than one tooth of the sawtooth (the interval of garbage collection or cache eviction), or the envelope is still a sawtooth.",
	"peak_envelope.fit_steps":             "Fit only this many recent steps of the envelope; 0 = all. Use it when the growth rate has changed.",
	"peak_envelope.allow_decline":         "Whether the forecast may fall: false (default) = a falling slope is flat and the forecast is not below the current envelope, against OOM; true = follow the line, possibly below the current peak.",
	"peak_envelope.safety_margin":         "Safety margin: the result is multiplied by (1+margin).",

	"combination.members":       "Ids of the member algorithms, comma separated, 2 to 6, for example ewma,holt_winters,theta. Only algorithms without required parameters (ewma, holt_winters, theta, hist_percentile, knn, naive ...), not combination itself. Members run with their default parameters, not those set on the algorithm page.",
	"combination.mode":          "inverse_error = weighted by the inverse of each member's mean absolute error over the recent windows of this load; median = the median of the member forecasts at each step.",
	"combination.error_windows": "How many recent forecast horizons measure the error of a member; more is steadier and slower. Only with mode=inverse_error; equal weights without enough history.",
	"combination.under_weight":  "How many times a forecast below the actual value counts in a member's error (as in the scoring, giving too little costs more). 1 = plain mean absolute error; default 2, favouring members that fall short less. Only with mode=inverse_error.",
	"combination.sharpness":     "Weight = (1/error) to this power. 1 = inverse to the error (the worst member still has a fair weight); larger favours the recent best, 6 almost picks only the best. Default 2. Only with mode=inverse_error.",
	"combination.recent_steps":  "Besides the recent horizons, these newest steps also count in a member's error: one that just followed a change deserves more trust than one that was right an hour ago. 0 = none. Default 3. Only with mode=inverse_error.",
	"combination.trim_ratio":    "Members whose error is above this multiple of the best member's take no part (weight 0). 0 = none removed; default 3. Only with mode=inverse_error; without enough history all weigh equally.",

	"ridge_ar.lags":                  "Number of lagged steps; only values before the target step are used.",
	"ridge_ar.calendar_features":     "Whether to add sine and cosine features of the UTC daily and weekly cycles (timestamps are known, nothing leaks from the future).",
	"ridge_ar.l2_lambda":             "Strength of the L2 penalty, scaled by the number of samples.",
	"ridge_ar.training_window_steps": "Train on this many of the latest samples; 0 = the whole history.",

	"gbdt.lags":                  "Number of lagged steps; only values before the target step are used.",
	"gbdt.calendar_features":     "Whether to add sine and cosine features of the UTC daily and weekly cycles.",
	"gbdt.n_estimators":          "Number of trees.",
	"gbdt.learning_rate":         "Shrinkage of each tree.",
	"gbdt.max_depth":             "Largest depth of a tree.",
	"gbdt.min_samples_leaf":      "Fewest samples in a leaf.",
	"gbdt.objective":             "squared = point forecast by squared error; quantile = the alpha quantile, for peak and capacity protection, whose coverage has to be checked.",
	"gbdt.alpha":                 "The quantile of the quantile objective; used only with objective=quantile.",
	"gbdt.training_window_steps": "Train on this many of the latest samples, to bound the training time; 0 = the whole history.",

	"covariate_lags": "How many recent steps of each covariate of the input set are features (only values before the target step; later steps keep the last observed value). Ignored without covariates.",
	"multi_step":     "Multi-step method: recursive = one model rolls forward using its own forecast as the next input (errors add up and long horizons drift to the mean); direct = one model per anchor step forecasts that step from observed values only, no accumulation, at about as many times the training cost as there are anchors.",
	"direct_anchors": "In direct mode, how many steps have a model of their own (evenly from step 1 to the last, the ones between interpolated); with a horizon no longer than this every step has one. Only with multi_step=direct.",

	"reset_on_change":     "Reset after a level change: find the last sudden change of level in the history (release, scaling, traffic switch) and forecast from what came after. Off, the whole history is used. A change is confirmed after at least 6 steps; when what came after is too short for the algorithm, the newest stretch it needs is used.",
	"change_threshold":    "Threshold of a change: how many times the noise the size of the change (without the earlier trend) must be; larger gives fewer false alarms. The noise is the robust standard deviation of the step-to-step changes. Only with reset_on_change=true.",
	"change_min_shift":    "Smallest change: at least this share of the level (0.2 = 20%), so tiny jumps of a very clean series do not count. Only with reset_on_change=true.",
	"quantile_level":      "Recommended quantile: 0 = point forecast; 0.9 etc. = the line the actual value stays under with about 90% confidence (conformal prediction, calibrated on the real errors of this algorithm in the recent windows of this load; needs more history and time). Must be above 0.5.",
	"calibration_windows": "Calibration windows: how many recent windows measure the error of this algorithm; more is steadier and slower (one more forecast per window). Only with a recommended quantile above 0.",
}

// chineseNotes is the cost and the history needed of each built-in algorithm in Chinese (see notes).
var chineseNotes = map[string][2]string{
	"naive":            {"每次预测 O(h)，无需训练", "1 个观测值"},
	"seasonal_naive":   {"每次预测 O(h)，无需训练", "season_length_steps 个观测值（一个完整周期）"},
	"ewma":             {"每次预测 O(n)，无需训练", "2 个观测值"},
	"damped_trend":     {"每次预测 O(n + window^2)，无需训练", "window_steps 个观测值（至少 3 个）"},
	"holt_winters":     {"每轮平滑 O(n)，系数自动选择时做小网格搜索", "含季节项时 2 × season_length_steps，否则 4 个观测值"},
	"model_service":    {"每次预测一个 HTTP 请求（Chronos-2 在 CPU 上约 0.1 秒）；微调是几十秒的后台请求", "30 个观测值（服务还有自己的上限）"},
	"theta":            {"每次预测 O(n)（平滑系数做小网格搜索），无需训练", "含季节项时 2 × season_length_steps，否则 4 个观测值"},
	"mstl":             {"每次预测 O(n × 周期数 × 3 轮)，无需训练", "最长周期的 2 倍：2 × daily_season_steps，设置了周季节时为 2 × weekly_season_steps"},
	"seasonal_profile": {"每次预测 O(n + horizon)，无需训练", "4 个观测值；by_weekday 的周几分桶需要两周历史，否则退到每天同一时刻，再退到整段历史"},
	"peak_envelope":    {"每次预测 O(n + points^2)，包络点最多 300 个，无需训练", "envelope_window_steps + 10 个观测值"},
	"combination":      {"各成员的预测，再加每个成员 error_windows 次预测，无需训练", "取成员中最短的要求；需要更多历史的成员被略去"},
	"ridge_ar":         {"拟合 O(n*lags^2)，预测 O(h*lags)；每次运行重新训练", "lags + 2 × 特征宽度 + 1 个观测值（特征宽度 = lags，启用日历特征时加 4）"},
	"gbdt":             {"拟合 O(trees*n*lags*bins)，每次运行重新训练；受 training_window_steps 限制", "lags + 4 × min_samples_leaf + 1 个观测值"},
	"hist_percentile":  {"每次预测 O(n log n)，无需训练", "4 个观测值"},
	"random_forest":    {"拟合 O(trees*n*lags*bins)，每次运行重新训练；受 training_window_steps 限制", "lags + 4 × min_samples_leaf + 1 个观测值"},
	"knn":              {"每次预测 O(n*window)，无需训练", "启用互斥区时 k × window + 1 个观测值（不启用时 window + k + 1），并且要有 k 个更早的、其后跟着预测视野的独立窗口"},
}

// inOtherLanguage adds to a built-in definition its words in the second language.
func inOtherLanguage(d *Definition) {
	if w, ok := englishAlgorithms[d.ID]; ok {
		d.DescriptionEn = w.description
		d.MethodEn = w.method
	}
	if n, ok := chineseNotes[d.ID]; ok {
		d.ComplexityZh, d.MinHistoryZh = n[0], n[1]
	}
	params := make([]ParamSpec, len(d.Params))
	for i, p := range d.Params {
		if text, ok := englishParams[d.ID+"."+p.Name]; ok {
			p.DescriptionEn = text
		} else {
			p.DescriptionEn = englishParams[p.Name]
		}
		params[i] = p
	}
	if len(params) > 0 {
		d.Params = params
	}
}

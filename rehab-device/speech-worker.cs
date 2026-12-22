using System;
using System.Collections.Generic;
using System.Diagnostics;
using System.Speech.Recognition;
using System.Threading;
using System.Web.Script.Serialization;

// Event handlers run in C#, not PowerShell runspaces. No audio is written to disk.
public static class LocalDictation {
    private static readonly object OutputLock = new object();
    private static readonly JavaScriptSerializer Json = new JavaScriptSerializer();
    private static void Emit(string kind, string key = null, object value = null) {
        lock (OutputLock) {
            var item = new Dictionary<string, object> { { "type", kind } };
            if (key != null) item[key] = value;
            Console.WriteLine(Json.Serialize(item));
            Console.Out.Flush();
        }
    }
    public static void Run(string wave) {
        RecognizerInfo info = null;
        foreach (var candidate in SpeechRecognitionEngine.InstalledRecognizers()) {
            if (candidate.Culture.Name == "zh-CN") { info = candidate; break; }
        }
        if (info == null) { Emit("error", "code", "unavailable"); return; }
        using (var completed = new ManualResetEvent(false))
        using (var stop = new ManualResetEvent(false))
        using (var engine = new SpeechRecognitionEngine(info)) {
            string phase = "recognizer";
            try {
                engine.LoadGrammar(new DictationGrammar());
                engine.InitialSilenceTimeout = TimeSpan.FromSeconds(12);
                engine.BabbleTimeout = TimeSpan.FromSeconds(12);
                engine.EndSilenceTimeout = TimeSpan.FromMilliseconds(700);
                engine.EndSilenceTimeoutAmbiguous = TimeSpan.FromMilliseconds(1000);
                phase = "microphone";
                if (String.IsNullOrEmpty(wave)) engine.SetInputToDefaultAudioDevice();
                else engine.SetInputToWaveFile(wave); // CLI validation only; never accepts HTTP file paths.
                phase = "recognizer";
                var meter = Stopwatch.StartNew();
                engine.AudioLevelUpdated += (sender, args) => {
                    if (meter.ElapsedMilliseconds >= 150) {
                        Emit("level", "value", args.AudioLevel); meter.Restart();
                    }
                };
                engine.SpeechRecognized += (sender, args) => Emit("result", "text", args.Result.Text);
                engine.RecognizeCompleted += (sender, args) => {
                    if (args.Error != null) Emit("error", "code", "recognizer");
                    completed.Set();
                };
                // Closing stdin also stops capture if the parent server goes away.
                var control = new Thread(() => {
                    Console.ReadLine();
                    try { stop.Set(); } catch (ObjectDisposedException) { }
                });
                control.IsBackground = true; control.Start();
                engine.RecognizeAsync(RecognizeMode.Multiple);
                Emit("ready");
                int reason = WaitHandle.WaitAny(new WaitHandle[] { completed, stop }, 60000);
                if (reason != 0) {
                    engine.RecognizeAsyncStop();
                    if (!completed.WaitOne(2000)) engine.RecognizeAsyncCancel();
                }
                Emit("done", "reason", reason == WaitHandle.WaitTimeout ? "limit" : reason == 1 ? "stopped" : "ended");
            } catch {
                Emit("error", "code", phase);
            } finally { engine.SetInputToNull(); }
        }
    }
}

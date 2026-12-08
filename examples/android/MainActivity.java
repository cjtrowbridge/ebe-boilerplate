package org.ebe.host;

import android.app.Activity;
import android.os.Bundle;
import org.ebe.mobilegame.EbitenView;
import org.ebe.mobilegame.Mobilegame;
import go.Seq;

public class MainActivity extends Activity {
    private EbitenView game;
    @Override public void onCreate(Bundle state) {
        super.onCreate(state);
        Seq.setContext(getApplicationContext());
        Mobilegame.start();
        game = new EbitenView(this) {
            @Override protected void onErrorOnGameUpdate(Exception error) {
                throw new RuntimeException(error);
            }
        };
        setContentView(game);
    }
    @Override protected void onPause() {
        game.suspendGame();
        super.onPause();
    }
    @Override protected void onResume() {
        super.onResume();
        if (game != null) game.resumeGame();
    }
}

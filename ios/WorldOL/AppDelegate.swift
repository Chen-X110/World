import UIKit
import Mobile

@main
class AppDelegate: UIResponder, UIApplicationDelegate {
    var window: UIWindow?

    func application(
        _ application: UIApplication,
        didFinishLaunchingWithOptions launchOptions: [UIApplication.LaunchOptionsKey: Any]?
    ) -> Bool {
        let resourceDir = Bundle.main.resourcePath ?? ""
        let docsDir = NSSearchPathForDirectoriesInDomains(.documentDirectory, .userDomainMask, true).first ?? NSTemporaryDirectory()

        // Initialize Go Ebitengine game + in-process server before creating EbitenViewController.
        MobileInit(resourceDir, docsDir)

        let window = UIWindow(frame: UIScreen.main.bounds)
        window.backgroundColor = .black
        window.rootViewController = GameContainerViewController()
        window.makeKeyAndVisible()
        self.window = window
        return true
    }
}

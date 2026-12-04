import UIKit
import WebKit
import Mobile

/// Thin UIKit container hosting Ebitengine's native Metal view + a compact draggable golden GM button.
/// The WKWebView for GM workbench is created lazily on tap and released on close (zero idle RAM).
final class GameContainerViewController: UIViewController {
    private let ebitenVC = MobileEbitenViewController()
    private let gmButton = UIButton(type: .custom)

    override var prefersStatusBarHidden: Bool { true }
    override var prefersHomeIndicatorAutoHidden: Bool { true }

    override func viewDidLoad() {
        super.viewDidLoad()
        view.backgroundColor = .black

        addChild(ebitenVC)
        ebitenVC.view.translatesAutoresizingMaskIntoConstraints = false
        view.addSubview(ebitenVC.view)
        NSLayoutConstraint.activate([
            ebitenVC.view.topAnchor.constraint(equalTo: view.topAnchor),
            ebitenVC.view.bottomAnchor.constraint(equalTo: view.bottomAnchor),
            ebitenVC.view.leadingAnchor.constraint(equalTo: view.leadingAnchor),
            ebitenVC.view.trailingAnchor.constraint(equalTo: view.trailingAnchor),
        ])
        ebitenVC.didMove(toParent: self)

        setupGmFab()
    }

    private func setupGmFab() {
        gmButton.frame = CGRect(x: 6, y: 48, width: 30, height: 30)
        gmButton.layer.cornerRadius = 15
        gmButton.layer.borderWidth = 1
        gmButton.layer.borderColor = UIColor(red: 0.94, green: 0.84, blue: 0.55, alpha: 1).cgColor
        gmButton.backgroundColor = UIColor(red: 0.77, green: 0.61, blue: 0.26, alpha: 0.92)
        gmButton.setTitle("GM", for: .normal)
        gmButton.setTitleColor(UIColor(red: 0.14, green: 0.09, blue: 0.02, alpha: 1), for: .normal)
        gmButton.titleLabel?.font = UIFont.boldSystemFont(ofSize: 10)
        gmButton.addTarget(self, action: #selector(openGm), for: .touchUpInside)

        let pan = UIPanGestureRecognizer(target: self, action: #selector(dragGm(_:)))
        gmButton.addGestureRecognizer(pan)
        view.addSubview(gmButton)
    }

    @objc private func dragGm(_ gesture: UIPanGestureRecognizer) {
        let delta = gesture.translation(in: view)
        var center = CGPoint(x: gmButton.center.x + delta.x, y: gmButton.center.y + delta.y)
        center.x = max(18, min(view.bounds.width - 18, center.x))
        center.y = max(36, min(view.bounds.height - 36, center.y))
        gmButton.center = center
        gesture.setTranslation(.zero, in: view)
    }

    @objc private func openGm() {
        let gmVC = GmWebViewController(urlString: "http://127.0.0.1:8079/")
        gmVC.modalPresentationStyle = .fullScreen
        present(gmVC, animated: true)
    }
}

final class GmWebViewController: UIViewController {
    private let urlString: String
    private var webView: WKWebView?

    init(urlString: String) {
        self.urlString = urlString
        super.init(nibName: nil, bundle: nil)
    }

    required init?(coder: NSCoder) { fatalError("init(coder:) not supported") }

    override func viewDidLoad() {
        super.viewDidLoad()
        view.backgroundColor = UIColor(red: 0.08, green: 0.06, blue: 0.05, alpha: 1)

        let topBar = UIView()
        topBar.translatesAutoresizingMaskIntoConstraints = false
        topBar.backgroundColor = UIColor(red: 0.14, green: 0.11, blue: 0.08, alpha: 1)
        view.addSubview(topBar)

        let titleLabel = UILabel()
        titleLabel.translatesAutoresizingMaskIntoConstraints = false
        titleLabel.text = "世界OL · GM 工作台"
        titleLabel.textColor = UIColor(red: 0.96, green: 0.85, blue: 0.56, alpha: 1)
        titleLabel.font = UIFont.boldSystemFont(ofSize: 15)
        topBar.addSubview(titleLabel)

        let closeBtn = UIButton(type: .system)
        closeBtn.translatesAutoresizingMaskIntoConstraints = false
        closeBtn.setTitle("关闭 ✕", for: .normal)
        closeBtn.setTitleColor(.white, for: .normal)
        closeBtn.titleLabel?.font = UIFont.boldSystemFont(ofSize: 14)
        closeBtn.addTarget(self, action: #selector(closeSelf), for: .touchUpInside)
        topBar.addSubview(closeBtn)

        let wv = WKWebView(frame: .zero, configuration: WKWebViewConfiguration())
        wv.translatesAutoresizingMaskIntoConstraints = false
        wv.isOpaque = false
        wv.backgroundColor = view.backgroundColor
        view.addSubview(wv)
        self.webView = wv

        let safe = view.safeAreaLayoutGuide
        NSLayoutConstraint.activate([
            topBar.topAnchor.constraint(equalTo: safe.topAnchor),
            topBar.leadingAnchor.constraint(equalTo: view.leadingAnchor),
            topBar.trailingAnchor.constraint(equalTo: view.trailingAnchor),
            topBar.heightAnchor.constraint(equalToConstant: 44),

            titleLabel.centerYAnchor.constraint(equalTo: topBar.centerYAnchor),
            titleLabel.leadingAnchor.constraint(equalTo: topBar.leadingAnchor, constant: 16),

            closeBtn.centerYAnchor.constraint(equalTo: topBar.centerYAnchor),
            closeBtn.trailingAnchor.constraint(equalTo: topBar.trailingAnchor, constant: -16),

            wv.topAnchor.constraint(equalTo: topBar.bottomAnchor),
            wv.bottomAnchor.constraint(equalTo: view.bottomAnchor),
            wv.leadingAnchor.constraint(equalTo: view.leadingAnchor),
            wv.trailingAnchor.constraint(equalTo: view.trailingAnchor),
        ])

        if let url = URL(string: urlString) {
            wv.load(URLRequest(url: url))
        }
    }

    @objc private func closeSelf() {
        dismiss(animated: true)
    }
}
